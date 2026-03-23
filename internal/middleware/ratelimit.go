package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"gin-secure-api/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// RateLimiterConfig 限流器配置
type RateLimiterConfig struct {
	RedisClient *redis.Client
	WindowSize  time.Duration // 滑动窗口大小
	MaxRequests int           // 窗口内最大请求数
	KeyPrefix   string        // Redis key 前缀
}

// DefaultRateLimiterConfig 返回默认配置
func DefaultRateLimiterConfig(redisClient *redis.Client) *RateLimiterConfig {
	return &RateLimiterConfig{
		RedisClient: redisClient,
		WindowSize:  time.Minute, // 1分钟窗口
		MaxRequests: 100,         // 每分钟最多100个请求
		KeyPrefix:   "rate_limit:",
	}
}

// Check_RateLimit 基于 IP 的滑动窗口限流中间件
func Check_RateLimit(config *RateLimiterConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		clientIP := c.ClientIP()
		key := fmt.Sprintf("%s%s", config.KeyPrefix, clientIP)

		now := time.Now().Unix()
		windowStart := now - int64(config.WindowSize.Seconds())

		ctx := context.Background()
		pipe := config.RedisClient.Pipeline()

		// 移除窗口外的旧记录
		pipe.ZRemRangeByScore(ctx, key, "0", fmt.Sprintf("%d", windowStart))

		// 添加当前请求时间戳
		pipe.ZAdd(ctx, key, redis.Z{
			Score:  float64(now),
			Member: now,
		})

		// 获取当前窗口内的请求数量
		countCmd := pipe.ZCard(ctx, key)

		// 设置 key 的过期时间
		pipe.Expire(ctx, key, config.WindowSize)

		_, err := pipe.Exec(ctx)
		if err != nil {
			utils.Error(c, http.StatusInternalServerError, "rate limit check failed")
			c.Abort()
			return
		}

		count := countCmd.Val()

		if count > int64(config.MaxRequests) {
			// 删除刚才添加的记录（因为这次请求不应该被计数）
			config.RedisClient.ZRem(ctx, key, now)

			c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", config.MaxRequests))
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("X-RateLimit-Window", fmt.Sprintf("%d", int(config.WindowSize.Seconds())))

			utils.Error(c, http.StatusTooManyRequests, "too many requests, please try again later")
			c.Abort()
			return
		}

		// 设置限流相关响应头
		remaining := config.MaxRequests - int(count)
		if remaining < 0 {
			remaining = 0
		}
		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", config.MaxRequests))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))
		c.Header("X-RateLimit-Window", fmt.Sprintf("%d", int(config.WindowSize.Seconds())))

		c.Next()
	}
}
