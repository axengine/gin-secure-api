package main

import (
	"log"

	"gin-secure-api/config"
	"gin-secure-api/internal/handler"
	"gin-secure-api/pkg/utils"

	"github.com/gin-gonic/gin"
)

func main() {
	log.Printf("Starting %s...", config.AppName)

	if err := utils.InitRedis("localhost:6379", "", 0); err != nil {
		log.Printf("Warning: Redis connection failed - %v", err)
		log.Println("Rate limiting will be disabled")
	}
	defer utils.CloseRedis()

	r := gin.Default()

	handler.Reg_Routes(r)

	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
