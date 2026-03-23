package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gin-secure-api/config"
	"gin-secure-api/pkg/utils"
)

// HealthStatus 健康检查响应数据
type HealthStatus struct {
	Status    string    `json:"status"`
	AppName   string    `json:"app_name"`
	Timestamp time.Time `json:"timestamp"`
	Version   string    `json:"version"`
}

// Reg_HealthRoutes 注册健康检查路由
func Reg_HealthRoutes(r *gin.Engine) {
	r.GET("/health", GetHealth)
}

// GetHealth 健康检查接口
func GetHealth(c *gin.Context) {
	status := HealthStatus{
		Status:    "healthy",
		AppName:   config.AppName,
		Timestamp: time.Now().UTC(),
		Version:   "1.0.0",
	}

	c.JSON(http.StatusOK, utils.NewJSONResponse(
		http.StatusOK,
		"service is running",
		status,
	))
}
