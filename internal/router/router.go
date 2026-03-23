package router

import (
	"gin-secure-api/config"
	"gin-secure-api/internal/handler"
	"gin-secure-api/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func Reg_Routes(r *gin.Engine, redisClient *redis.Client) {
	r.Use(middleware.Check_RequestID())
	r.Use(middleware.Check_Recovery())

	if redisClient != nil {
		limiter := middleware.NewRateLimiter(redisClient, config.DefaultRateLimitConfig())
		r.Use(middleware.Check_RateLimit(limiter))
	}

	r.GET("/health", handler.Handle_Health)
	r.GET("/test/panic", handler.Handle_Panic)
	r.GET("/test/error", handler.Handle_Error)
}
