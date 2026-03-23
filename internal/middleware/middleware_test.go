package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"gin-secure-api/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestCheck_RequestID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.Use(Check_RequestID())

	r.GET("/test", func(c *gin.Context) {
		requestID, exists := c.Get("request_id")
		assert.True(t, exists)
		assert.NotEmpty(t, requestID)
		c.String(http.StatusOK, "ok")
	})

	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.NotEmpty(t, w.Header().Get("X-Request-ID"))
}

func TestCheck_ErrorHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.Use(Check_RequestID())
	r.Use(Check_ErrorHandler())

	r.GET("/panic", func(c *gin.Context) {
		panic("test panic error")
	})

	req, _ := http.NewRequest(http.MethodGet, "/panic", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "test panic error")
	assert.Contains(t, w.Body.String(), "request_id")
}

func TestCheck_ErrorHandlerStringPanic(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.Use(Check_RequestID())
	r.Use(Check_ErrorHandler())

	r.GET("/panic-string", func(c *gin.Context) {
		panic("string panic")
	})

	req, _ := http.NewRequest(http.MethodGet, "/panic-string", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "string panic")
	assert.Contains(t, w.Body.String(), "request_id")
}

func TestCheck_RateLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	err := utils.InitRedis("localhost:6379", "", 1)
	if err != nil {
		t.Skip("Redis not available, skipping rate limit test")
		return
	}

	r := gin.Default()
	r.Use(Check_RequestID())
	r.Use(Check_RateLimit(utils.GetRedisClient(), 2, time.Second*5))

	r.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	req.RemoteAddr = "192.168.1.1:12345"

	for i := 0; i < 3; i++ {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if i < 2 {
			assert.Equal(t, http.StatusOK, w.Code, "Request %d should succeed", i+1)
		} else {
			assert.Equal(t, http.StatusTooManyRequests, w.Code, "Third request should be rate limited")
			assert.Contains(t, w.Body.String(), "Rate limit exceeded")
		}
	}
}
