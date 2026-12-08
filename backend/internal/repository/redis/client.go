package redis

import (
	"github.com/redis/go-redis/v9"
)

type Sessions struct{ *redis.Client }

func New(address string) *Sessions { return &Sessions{redis.NewClient(&redis.Options{Addr: address})} }
