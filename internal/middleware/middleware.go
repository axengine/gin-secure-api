package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"gin-secure-api/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func Check_RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := utils.GenerateRequestID()
		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()
	}
}

func Check_ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				var errorMsg string
				switch e := err.(type) {
				case error:
					errorMsg = e.Error()
				case string:
					errorMsg = e
				default:
					errorMsg = fmt.Sprintf("%v", e)
				}
				utils.ErrorResponse(c, http.StatusInternalServerError, errorMsg)
				c.Abort()
			}
		}()
		c.Next()
	}
}

func Check_RateLimit(redisClient *redis.Client, limit int, windowSize time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		if redisClient == nil {
			c.Next()
			return
		}

		ip := c.ClientIP()
		key := fmt.Sprintf("rate_limit:%s", ip)
		now := time.Now().UnixNano()

		ctx := context.Background()

		pipe := redisClient.TxPipeline()
		pipe.ZRemRangeByScore(ctx, key, "0", strconv.FormatInt(now-windowSize.Nanoseconds(), 10))
		pipe.ZAdd(ctx, key, redis.Z{Score: float64(now), Member: now})
		pipe.Expire(ctx, key, windowSize)
		pipe.ZCard(ctx, key)

		results, err := pipe.Exec(ctx)
		if err != nil {
			utils.ErrorResponse(c, http.StatusInternalServerError, "Rate limit check failed")
			c.Abort()
			return
		}

		count, ok := results[3].(*redis.IntCmd)
		if !ok {
			utils.ErrorResponse(c, http.StatusInternalServerError, "Rate limit check failed")
			c.Abort()
			return
		}

		if count.Val() > int64(limit) {
			utils.ErrorResponse(c, http.StatusTooManyRequests, "Rate limit exceeded")
			c.Abort()
			return
		}

		c.Next()
	}
}
