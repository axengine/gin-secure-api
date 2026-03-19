package handler

import (
	"github.com/gin-gonic/gin"
	"gin-secure-api/config"
	"gin-secure-api/pkg/utils"
)

type HealthResponse struct {
	Status  string `json:"status"`
	AppName string `json:"app_name"`
}

func Handle_Health(c *gin.Context) {
	utils.SuccessResponse(c, HealthResponse{
		Status:  "ok",
		AppName: config.AppName,
	})
}

func Reg_HealthRoutes(r *gin.Engine) {
	r.GET("/health", Handle_Health)
}
