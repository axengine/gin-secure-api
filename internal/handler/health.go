package handler

import (
	"gin-secure-api/config"
	"gin-secure-api/pkg/utils"
	"runtime"
	"time"

	"github.com/gin-gonic/gin"
)

type HealthResponse struct {
	Status     string `json:"status"`
	AppName    string `json:"app_name"`
	Timestamp  string `json:"timestamp"`
	GoVersion  string `json:"go_version"`
	Goroutines int    `json:"goroutines"`
}

func Handle_Health(c *gin.Context) {
	response := HealthResponse{
		Status:     "ok",
		AppName:    config.AppName,
		Timestamp:  time.Now().Format(time.RFC3339),
		GoVersion:  runtime.Version(),
		Goroutines: runtime.NumGoroutine(),
	}
	utils.Success(c, response)
}
