package middleware

import (
	"context"
	"fmt"
	"gin-secure-api/config"
	"gin-secure-api/pkg/utils"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type RateLimiter struct {
	client *redis.Client
	config config.RateLimitConfig
}

func NewRateLimiter(client *redis.Client, cfg config.RateLimitConfig) *RateLimiter {
	return &RateLimiter{
		client: client,
		config: cfg,
	}
}

func Check_RateLimit(limiter *RateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		key := fmt.Sprintf("%s%s", limiter.config.KeyPrefix, ip)

		ctx := context.Background()
		now := time.Now().UnixNano()

		windowStart := now - limiter.config.Window.Nanoseconds()

		pipe := limiter.client.Pipeline()
		pipe.ZRemRangeByScore(ctx, key, "0", fmt.Sprintf("%d", windowStart))
		pipe.ZAdd(ctx, key, redis.Z{Score: float64(now), Member: now})
		countCmd := pipe.ZCard(ctx, key)
		pipe.Expire(ctx, key, limiter.config.Window)

		_, err := pipe.Exec(ctx)
		if err != nil {
			utils.Error(c, http.StatusInternalServerError, "rate limit check failed")
			c.Abort()
			return
		}

		count, err := countCmd.Result()
		if err != nil {
			utils.Error(c, http.StatusInternalServerError, "rate limit check failed")
			c.Abort()
			return
		}

		if count > limiter.config.MaxCount {
			utils.Error(c, http.StatusTooManyRequests, "rate limit exceeded")
			c.Abort()
			return
		}

		c.Next()
	}
}
