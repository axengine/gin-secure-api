package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"gin-secure-api/internal/handler"
	"gin-secure-api/internal/middleware"
	"gin-secure-api/pkg/utils"
)

// setupTestRouter 设置测试路由
func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	// 使用恢复中间件
	r.Use(middleware.Check_Recovery())

	// 注册健康检查路由
	handler.Reg_HealthRoutes(r)

	// 添加测试路由
	r.GET("/test", func(c *gin.Context) {
		utils.Success(c, "test success")
	})

	// 添加 panic 测试路由
	r.GET("/test-panic", func(c *gin.Context) {
		panic("test panic")
	})

	return r
}

// TestHealthEndpoint 测试健康检查端点
func TestHealthEndpoint(t *testing.T) {
	router := setupTestRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response utils.JSONResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	assert.Equal(t, 200, response.Code)
	assert.Equal(t, "service is running", response.Message)
	assert.NotEmpty(t, response.RequestID)
}

// TestRecoveryMiddleware 测试恢复中间件
func TestRecoveryMiddleware(t *testing.T) {
	router := setupTestRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test-panic", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var response utils.JSONResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	assert.Equal(t, http.StatusInternalServerError, response.Code)
	assert.Equal(t, "internal server error", response.Message)
	assert.NotEmpty(t, response.RequestID)
}

// TestNormalRequest 测试正常请求
func TestNormalRequest(t *testing.T) {
	router := setupTestRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response utils.JSONResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	assert.Equal(t, 200, response.Code)
	assert.Equal(t, "success", response.Message)
	assert.NotEmpty(t, response.RequestID)
}

// TestRouteRegistration 测试路由注册
func TestRouteRegistration(t *testing.T) {
	router := setupTestRouter()

	routes := router.Routes()

	// 验证所有路由都已注册
	routePaths := make(map[string]bool)
	for _, route := range routes {
		routePaths[route.Method+" "+route.Path] = true
	}

	assert.True(t, routePaths["GET /health"], "Health route should be registered")
	assert.True(t, routePaths["GET /test"], "Test route should be registered")
	assert.True(t, routePaths["GET /test-panic"], "Test panic route should be registered")
}

// TestJSONResponseFormat 测试 JSON 响应格式
func TestJSONResponseFormat(t *testing.T) {
	router := setupTestRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	router.ServeHTTP(w, req)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	// 验证所有必需字段都存在
	assert.Contains(t, response, "code")
	assert.Contains(t, response, "message")
	assert.Contains(t, response, "request_id")
	assert.Contains(t, response, "data")

	// 验证字段类型
	assert.IsType(t, float64(0), response["code"])
	assert.IsType(t, "", response["message"])
	assert.IsType(t, "", response["request_id"])
}

// TestMiddlewareExecutionOrder 测试中间件执行顺序
func TestMiddlewareExecutionOrder(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	executionOrder := []string{}

	// 第一个中间件
	r.Use(func(c *gin.Context) {
		executionOrder = append(executionOrder, "middleware1_before")
		c.Next()
		executionOrder = append(executionOrder, "middleware1_after")
	})

	// 恢复中间件
	r.Use(middleware.Check_Recovery())

	// 第二个中间件
	r.Use(func(c *gin.Context) {
		executionOrder = append(executionOrder, "middleware2_before")
		c.Next()
		executionOrder = append(executionOrder, "middleware2_after")
	})

	r.GET("/test", func(c *gin.Context) {
		executionOrder = append(executionOrder, "handler")
		utils.Success(c, "ok")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)

	// 验证执行顺序
	expected := []string{
		"middleware1_before",
		"middleware2_before",
		"handler",
		"middleware2_after",
		"middleware1_after",
	}
	assert.Equal(t, expected, executionOrder)
}
