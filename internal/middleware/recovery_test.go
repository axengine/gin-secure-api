package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"gin-secure-api/pkg/utils"
)

// TestCheck_Recovery_CapturesPanic 测试中间件是否能捕获 panic
func TestCheck_Recovery_CapturesPanic(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	// 注册恢复中间件
	r.Use(Check_Recovery())

	// 注册一个会 panic 的路由
	r.GET("/panic", func(c *gin.Context) {
		panic("test panic")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/panic", nil)
	r.ServeHTTP(w, req)

	// 验证状态码
	assert.Equal(t, http.StatusInternalServerError, w.Code)

	// 解析响应
	var response utils.JSONResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	// 验证响应结构
	assert.Equal(t, http.StatusInternalServerError, response.Code)
	assert.Equal(t, "internal server error", response.Message)
	assert.NotEmpty(t, response.RequestID)
}

// TestCheck_Recovery_NormalRequest 测试正常请求不受影响
func TestCheck_Recovery_NormalRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	// 注册恢复中间件
	r.Use(Check_Recovery())

	// 注册一个正常的路由
	r.GET("/normal", func(c *gin.Context) {
		c.JSON(http.StatusOK, utils.NewJSONResponse(200, "ok", "data"))
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/normal", nil)
	r.ServeHTTP(w, req)

	// 验证状态码
	assert.Equal(t, http.StatusOK, w.Code)

	// 解析响应
	var response utils.JSONResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	// 验证响应结构
	assert.Equal(t, 200, response.Code)
	assert.Equal(t, "ok", response.Message)
	assert.NotEmpty(t, response.RequestID)
}

// TestCheck_Recovery_MiddlewareOrder 测试中间件执行顺序
func TestCheck_Recovery_MiddlewareOrder(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	executionOrder := []string{}

	// 注册恢复中间件
	r.Use(func(c *gin.Context) {
		executionOrder = append(executionOrder, "recovery_before")
		Check_Recovery()(c)
		executionOrder = append(executionOrder, "recovery_after")
	})

	// 注册一个会 panic 的路由
	r.GET("/panic", func(c *gin.Context) {
		executionOrder = append(executionOrder, "handler")
		panic("test panic")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/panic", nil)
	r.ServeHTTP(w, req)

	// 验证执行顺序 - 即使发生 panic，recovery_after 也应该被执行（因为 panic 被恢复了）
	assert.Equal(t, []string{"recovery_before", "handler", "recovery_after"}, executionOrder)
}
