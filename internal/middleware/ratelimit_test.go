package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func TestCheck_RateLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		t.Skip("Redis not available, skipping rate limit test")
	}

	t.Run("should allow requests under limit", func(t *testing.T) {
		r := gin.New()

		r.Use(Check_RateLimit(RateLimiterConfig{
			RedisClient: rdb,
			WindowSize:  time.Minute,
			MaxRequests: 100,
		}))
		r.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "ok"})
		})

		req, _ := http.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "192.168.1.1:12345"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
		}
	})
}

func TestRateLimiterConfig(t *testing.T) {
	config := RateLimiterConfig{
		WindowSize:  time.Minute,
		MaxRequests: 100,
	}

	if config.WindowSize != time.Minute {
		t.Errorf("Expected window size %v, got %v", time.Minute, config.WindowSize)
	}

	if config.MaxRequests != 100 {
		t.Errorf("Expected max requests %d, got %d", 100, config.MaxRequests)
	}
}
