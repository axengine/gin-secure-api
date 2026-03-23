package handler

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

func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	Reg_HealthRoutes(r)
	return r
}

// TestGetHealth 测试健康检查接口
func TestGetHealth(t *testing.T) {
	router := setupRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	router.ServeHTTP(w, req)

	// 验证状态码
	assert.Equal(t, http.StatusOK, w.Code)

	// 解析响应
	var response utils.JSONResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	// 验证响应结构
	assert.Equal(t, 200, response.Code)
	assert.Equal(t, "service is running", response.Message)
	assert.NotEmpty(t, response.RequestID)

	// 验证响应数据
	data, ok := response.Data.(map[string]interface{})
	assert.True(t, ok)
	assert.Equal(t, "healthy", data["status"])
	assert.Equal(t, config.AppName, data["app_name"])
	assert.NotEmpty(t, data["timestamp"])
	assert.Equal(t, "1.0.0", data["version"])
}

// TestReg_HealthRoutes 测试路由注册
func TestReg_HealthRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	// 注册路由
	Reg_HealthRoutes(r)

	// 测试路由是否存在
	routes := r.Routes()
	found := false
	for _, route := range routes {
		if route.Path == "/health" && route.Method == "GET" {
			found = true
			break
		}
	}
	assert.True(t, found, "Health route should be registered")
}

// TestHealthResponseStructure 测试健康检查响应结构
func TestHealthResponseStructure(t *testing.T) {
	status := HealthStatus{
		Status:  "healthy",
		AppName: config.AppName,
		Version: "1.0.0",
	}

	assert.Equal(t, "healthy", status.Status)
	assert.Equal(t, config.AppName, status.AppName)
	assert.Equal(t, "1.0.0", status.Version)
}
