package redisClient

import (
	"sync"

	"github.com/redis/go-redis/v9"
)

var (
	once        sync.Once
	redisClient *redis.Client
)

func GetRedisCLient() *redis.Client {
	once.Do(func() {
		redisClient = redis.NewClient(&redis.Options{
			Addr:     "localhost:6379",
			Password: "",
			DB:       0,
		})
	})
	return redisClient
}
