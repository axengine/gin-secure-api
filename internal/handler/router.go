package handler

import (
	"gin-secure-api/internal/middleware"

	"github.com/gin-gonic/gin"
)

func Reg_Routes(r *gin.Engine) {
	r.Use(middleware.Check_ErrorHandler())
	r.Use(middleware.Check_RateLimit())

	r.GET("/health", HealthCheck)
}
