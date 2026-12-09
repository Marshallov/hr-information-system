package redis

import (
	"context"
	"errors"
	"testing"

	driver "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"

	"hr-information-system/internal/domain"
)

// Intercept the command before the client opens a network connection.
type commandHook func(driver.Cmder) error

func (h commandHook) DialHook(next driver.DialHook) driver.DialHook { return next }

func (h commandHook) ProcessPipelineHook(next driver.ProcessPipelineHook) driver.ProcessPipelineHook {
	return next
}

func (h commandHook) ProcessHook(driver.ProcessHook) driver.ProcessHook {
	return func(_ context.Context, cmd driver.Cmder) error { return h(cmd) }
}

func TestSessionCommands(t *testing.T) {
	ctx := t.Context()
	const key = "hris:session:token"
	for _, tc := range []struct {
		name string
		want []any
		call func(*Sessions) error
	}{
		{"save", []any{"set", key, "7:3", "ex", int64(domain.SessionLifetime.Seconds())}, func(s *Sessions) error { return s.Save(ctx, "token", 7, 3) }},
		{"remove", []any{"del", key}, func(s *Sessions) error { return s.Remove(ctx, "token") }},
		{"ready", []any{"ping"}, func(s *Sessions) error { return s.Ready(ctx) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := New("unused")
			defer s.Close()
			called := false
			s.AddHook(commandHook(func(cmd driver.Cmder) error { called = true; require.Equal(t, tc.want, cmd.Args()); return nil }))
			require.NoError(t, tc.call(s))
			require.True(t, called)
		})
	}
}

func TestLookup(t *testing.T) {
	offline := errors.New("redis unavailable")
	for _, tc := range []struct {
		name, value     string
		driverErr, want error
		invalid         bool
	}{
		{"valid", "7:3", nil, nil, false}, {"expired", "", driver.Nil, domain.Unauthorized, false}, {"offline", "", offline, offline, false}, {"invalid id", "x:3", nil, nil, true}, {"invalid version", "7:x", nil, nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := New("unused")
			defer s.Close()
			s.AddHook(commandHook(func(cmd driver.Cmder) error {
				require.Equal(t, []any{"get", "hris:session:token"}, cmd.Args())
				cmd.(*driver.StringCmd).SetVal(tc.value)
				return tc.driverErr
			}))
			id, v, err := s.Lookup(t.Context(), "token")
			if tc.invalid {
				require.Error(t, err)
				return
			}
			require.ErrorIs(t, err, tc.want)
			if err == nil {
				require.Equal(t, int64(7), id)
				require.Equal(t, int64(3), v)
			}
		})
	}
}
