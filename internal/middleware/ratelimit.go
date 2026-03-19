package middleware

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"gin-secure-api/config"
	"gin-secure-api/pkg/utils"
)

func Check_RateLimit(cfg *config.RateLimitConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		clientIP := c.ClientIP()
		key := fmt.Sprintf("ratelimit:%s", clientIP)

		allowed, currentCount, err := utils.SlidingWindowAllow(
			utils.Ctx,
			key,
			cfg.WindowSize,
			cfg.MaxRequests,
		)

		if err != nil {
			utils.Error(c, http.StatusInternalServerError, "rate limit check failed")
			c.Abort()
			return
		}

		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", cfg.MaxRequests))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", cfg.MaxRequests-currentCount))

		if !allowed {
			utils.Error(c, http.StatusTooManyRequests, "too many requests")
			c.Abort()
			return
		}

		c.Next()
	}
}
