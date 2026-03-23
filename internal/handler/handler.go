package handler

import (
	"net/http"

	"gin-secure-api/pkg/utils"

	"github.com/gin-gonic/gin"
)

func HealthCheck(c *gin.Context) {
	utils.SuccessResponse(c, http.StatusOK, "Service is healthy", map[string]string{
		"status": "ok",
	})
}

func TestPanic(c *gin.Context) {
	panic("test panic")
}
