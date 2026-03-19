package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gin-secure-api/config"
	"gin-secure-api/pkg/utils"
)

func HealthCheck(c *gin.Context) {
	data := map[string]interface{}{
		"status":  "healthy",
		"app":     config.AppName,
		"version": "1.0.0",
	}
	c.JSON(http.StatusOK, utils.NewJSONResponse(200, "success", data))
}
