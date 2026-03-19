package handler

import (
	"net/http"

	"gin-secure-api/pkg/utils"

	"github.com/gin-gonic/gin"
)

func HealthCheck(c *gin.Context) {
	response := utils.NewJSONResponse(
		http.StatusOK,
		"Service is healthy",
		map[string]string{
			"status": "ok",
		},
	)
	c.JSON(http.StatusOK, response)
}
