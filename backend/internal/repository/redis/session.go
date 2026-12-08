package redis

import (
	"context"
	"errors"
	"strconv"
	"strings"

	driver "github.com/redis/go-redis/v9"

	"hr-information-system/internal/domain"
)

func (s *Sessions) Save(ctx context.Context, token string, id, version int64) error {
	return s.Set(ctx, "hris:session:"+token, strconv.FormatInt(id, 10)+":"+strconv.FormatInt(version, 10), domain.SessionLifetime).Err()
}

func (s *Sessions) Lookup(ctx context.Context, token string) (int64, int64, error) {
	v, err := s.Get(ctx, "hris:session:"+token).Result()
	if errors.Is(err, driver.Nil) {
		return 0, 0, domain.Unauthorized
	}
	if err != nil {
		return 0, 0, err
	}

	a, b, _ := strings.Cut(v, ":")
	id, err := strconv.ParseInt(a, 10, 64)
	if err != nil {
		return 0, 0, err
	}

	version, err := strconv.ParseInt(b, 10, 64)
	return id, version, err
}

func (s *Sessions) Remove(ctx context.Context, token string) error {
	return s.Del(ctx, "hris:session:"+token).Err()
}

func (s *Sessions) Ready(ctx context.Context) error { return s.Ping(ctx).Err() }
