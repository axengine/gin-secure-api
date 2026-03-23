package config

import (
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisConfig struct {
	Addr         string
	Password     string
	DB           int
	PoolSize     int
	MinIdleConns int
}

func DefaultRedisConfig() RedisConfig {
	return RedisConfig{
		Addr:         "localhost:6379",
		Password:     "",
		DB:           0,
		PoolSize:     10,
		MinIdleConns: 5,
	}
}

func NewRedisClient(cfg RedisConfig) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
	})
}

type RateLimitConfig struct {
	Window   time.Duration
	MaxCount int64
	KeyPrefix string
}

func DefaultRateLimitConfig() RateLimitConfig {
	return RateLimitConfig{
		Window:    time.Minute,
		MaxCount:  100,
		KeyPrefix: "ratelimit:",
	}
}
