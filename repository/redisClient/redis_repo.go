package redisClient

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisRepository struct {
	RedisClient *redis.Client
}

type ICache interface {
	GetByKey(context.Context, string) string
	Set(context.Context, string, string, time.Duration)
}

func (rp *RedisRepository) GetByKey(ctx context.Context, key string) (value string) {
	err := rp.RedisClient.Get(ctx, key).Scan(&value)

	if err != nil {
		return ""
	}
	return value
}

func (rp *RedisRepository) Set(ctx context.Context, key string, value string, ttl time.Duration) {
	rp.RedisClient.Set(ctx, key, value, ttl).Result()
}
