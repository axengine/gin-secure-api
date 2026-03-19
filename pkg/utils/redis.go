package utils

import (
	"context"
	"fmt"
	"time"

	"gin-secure-api/config"

	"github.com/redis/go-redis/v9"
)

var (
	RedisClient *redis.Client
	Ctx         = context.Background()
)

func InitRedis(cfg *config.RedisConfig) error {
	RedisClient = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	_, err := RedisClient.Ping(Ctx).Result()
	if err != nil {
		return fmt.Errorf("failed to connect to redis: %w", err)
	}
	return nil
}

func CloseRedis() error {
	if RedisClient != nil {
		return RedisClient.Close()
	}
	return nil
}

func SlidingWindowAllow(ctx context.Context, key string, windowSize int64, maxRequests int64) (bool, int64, error) {
	if RedisClient == nil {
		return true, 0, nil
	}

	now := time.Now().Unix()
	windowStart := now - windowSize

	pipe := RedisClient.Pipeline()

	pipe.ZRemRangeByScore(ctx, key, "0", fmt.Sprintf("%d", windowStart))
	pipe.ZCard(ctx, key)
	pipe.ZAdd(ctx, key, redis.Z{Score: float64(now), Member: now})
	pipe.Expire(ctx, key, time.Duration(windowSize)*time.Second)

	results, err := pipe.Exec(ctx)
	if err != nil {
		return false, 0, err
	}

	count := results[1].(*redis.IntCmd).Val()

	if count >= maxRequests {
		RedisClient.ZRem(ctx, key, now)
		return false, count, nil
	}

	return true, count + 1, nil
}
