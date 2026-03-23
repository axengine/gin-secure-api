package handler

import (
	"time"

	"gin-secure-api/internal/middleware"
	"gin-secure-api/pkg/utils"

	"github.com/gin-gonic/gin"
)

func Reg_Routes(r *gin.Engine) {
	r.Use(middleware.Check_RequestID())
	r.Use(middleware.Check_ErrorHandler())

	rateLimitMiddleware := middleware.Check_RateLimit(utils.GetRedisClient(), 10, time.Minute)

	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", rateLimitMiddleware, HealthCheck)
		v1.GET("/test-panic", rateLimitMiddleware, TestPanic)
	}

	r.GET("/health", rateLimitMiddleware, HealthCheck)
}
