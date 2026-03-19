package handler

import (
	"github.com/gin-gonic/gin"
	"gin-secure-api/config"
	"gin-secure-api/internal/middleware"
)

func Reg_Routes(r *gin.Engine, cfg *config.Config) {
	r.Use(middleware.Check_Recovery())
	r.Use(middleware.Check_RateLimit(&cfg.RateLimit))

	r.GET("/health", HealthCheck)
}
