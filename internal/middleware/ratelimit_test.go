package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"gin-secure-api/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestCheck_RateLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.Use(Check_RateLimit())

	r.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	req, _ := http.NewRequest("GET", "/test", nil)
	req.RemoteAddr = "192.168.1.1:12345"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestCheck_RateLimit_WithoutRedis(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.Use(Check_RateLimit())

	r.GET("/test", func(c *gin.Context) {
		response := utils.NewJSONResponse(http.StatusOK, "ok", nil)
		c.JSON(http.StatusOK, response)
	})

	req, _ := http.NewRequest("GET", "/test", nil)
	req.RemoteAddr = "192.168.1.2:12345"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response utils.JSONResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, response.Code)
	assert.NotEmpty(t, response.RequestID)
}
