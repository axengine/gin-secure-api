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

const (
	windowSize  = 60 * time.Second
	maxRequests = 100
)

func Check_RateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		if utils.RedisClient == nil {
			c.Next()
			return
		}

		ip := c.ClientIP()
		key := fmt.Sprintf("ratelimit:%s", ip)
		now := time.Now().Unix()

		ctx := context.Background()
		pipe := utils.RedisClient.Pipeline()

		pipe.ZRemRangeByScore(ctx, key, "0", strconv.FormatInt(now-int64(windowSize.Seconds()), 10))
		pipe.ZAdd(ctx, key, redis.Z{Score: float64(now), Member: now})
		pipe.ZCount(ctx, key, "-inf", "+inf")
		pipe.Expire(ctx, key, windowSize)

		cmders, err := pipe.Exec(ctx)
		if err != nil {
			c.Next()
			return
		}

		count, err := cmders[2].(*redis.IntCmd).Result()
		if err != nil {
			c.Next()
			return
		}

		if count > maxRequests {
			response := utils.NewJSONResponse(
				http.StatusTooManyRequests,
				"Rate limit exceeded",
				nil,
			)
			c.JSON(http.StatusTooManyRequests, response)
			c.Abort()
			return
		}

		c.Next()
	}
}
