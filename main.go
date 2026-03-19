package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"gin-secure-api/config"
	"gin-secure-api/internal/handler"
	"gin-secure-api/pkg/utils"
)

func main() {
	cfg := config.Load()

	if err := utils.InitRedis(&cfg.Redis); err != nil {
		log.Printf("Warning: Redis connection failed: %v", err)
		log.Println("Continuing without Redis...")
	} else {
		log.Println("Redis connected successfully")
		defer utils.CloseRedis()
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()

	handler.Reg_Routes(r, cfg)

	addr := ":" + cfg.Server.Port
	log.Printf("Starting %s server on %s", config.AppName, addr)
	
	server := &http.Server{
		Addr:    addr,
		Handler: r,
	}
	
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
