package main

import (
	"log"

	"gin-secure-api/internal/handler"
	"gin-secure-api/pkg/utils"

	"github.com/gin-gonic/gin"
)

func main() {
	err := utils.InitRedis("localhost:6379", "", 0)
	if err != nil {
		log.Printf("Warning: Redis connection failed: %v", err)
		log.Println("Rate limiting will be disabled")
	}

	r := gin.Default()

	handler.Reg_Routes(r)

	log.Println("Server starting on :8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
