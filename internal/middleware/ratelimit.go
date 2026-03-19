package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gin-secure-api/pkg/utils"
)

type RateLimiterConfig struct {
	RedisClient *redis.Client
	WindowSize  time.Duration
	MaxRequests int64
}

func Check_RateLimit(config RateLimiterConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		key := fmt.Sprintf("ratelimit:%s", ip)
		ctx := context.Background()
		now := time.Now().UnixNano()
		windowStart := now - config.WindowSize.Nanoseconds()

		pipe := config.RedisClient.Pipeline()
		pipe.ZRemRangeByScore(ctx, key, "0", fmt.Sprintf("%d", windowStart))
		pipe.ZAdd(ctx, key, redis.Z{Score: float64(now), Member: now})
		pipe.Expire(ctx, key, config.WindowSize)
		cmd := pipe.ZCard(ctx, key)
		_, err := pipe.Exec(ctx)

		if err != nil {
			utils.ErrorResponse(c, http.StatusInternalServerError, "rate limit check failed")
			c.Abort()
			return
		}

		count, err := cmd.Result()
		if err != nil {
			utils.ErrorResponse(c, http.StatusInternalServerError, "rate limit check failed")
			c.Abort()
			return
		}

		if count > config.MaxRequests {
			utils.ErrorResponse(c, http.StatusTooManyRequests, "too many requests")
			c.Abort()
			return
		}

		c.Next()
	}
}
