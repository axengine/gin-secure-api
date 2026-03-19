package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gin-secure-api/config"
	"gin-secure-api/pkg/utils"
)

func TestCheck_Recovery(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Check_Recovery())

	r.GET("/panic", func(c *gin.Context) {
		panic("test panic")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/panic", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var response utils.JSONResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	assert.Equal(t, 500, response.Code)
	assert.Contains(t, response.Message, "internal server error")
	assert.NotEmpty(t, response.RequestID)
}

func TestCheck_Recovery_NormalRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Check_Recovery())

	r.GET("/normal", func(c *gin.Context) {
		c.JSON(200, utils.NewJSONResponse(200, "ok", nil))
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/normal", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response utils.JSONResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	assert.Equal(t, 200, response.Code)
	assert.Equal(t, "ok", response.Message)
}

func TestCheck_RateLimit_WithoutRedis(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	cfg := &config.RateLimitConfig{
		WindowSize:  60,
		MaxRequests: 2,
	}

	r.Use(Check_RateLimit(cfg))

	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, utils.NewJSONResponse(200, "ok", nil))
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)
}

func TestCheck_RateLimitHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	cfg := &config.RateLimitConfig{
		WindowSize:  60,
		MaxRequests: 100,
	}

	r.Use(Check_RateLimit(cfg))

	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, utils.NewJSONResponse(200, "ok", nil))
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)

	limit := w.Header().Get("X-RateLimit-Limit")
	remaining := w.Header().Get("X-RateLimit-Remaining")

	assert.NotEmpty(t, limit)
	assert.NotEmpty(t, remaining)
	assert.Equal(t, "100", limit)
}
