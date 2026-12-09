package main

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"hr-information-system/internal/config"
)

func TestLoggerLevel(t *testing.T) {
	for _, env := range []string{"local", "production"} {
		logger := NewLogger(env)
		require.Equal(t, env == "local", logger.Core().Enabled(zapcore.DebugLevel))
		require.True(t, logger.Core().Enabled(zapcore.InfoLevel))
	}
}

func TestStartupStopsOnInvalidDatabaseAddress(t *testing.T) {
	cfg := config.Config{PsqlDB: config.PsqlDB{Address: "localhost:invalid", Name: "unused"}}
	require.Error(t, run(&cfg, zap.NewNop()))
}
