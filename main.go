package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"gin-secure-api/config"
	"gin-secure-api/internal/handler"
	"gin-secure-api/internal/middleware"
)

func main() {
	// 设置 Gin 模式
	gin.SetMode(gin.ReleaseMode)

	// 创建 Gin 引擎
	r := gin.New()

	// 使用全局错误恢复中间件（必须最先注册）
	r.Use(middleware.Check_Recovery())

	// 初始化 Redis 客户端
	redisClient := initRedis()
	defer redisClient.Close()

	// 配置限流中间件
	rateLimitConfig := middleware.DefaultRateLimiterConfig(redisClient)
	// 为了演示效果，设置为每秒10个请求
	rateLimitConfig.WindowSize = time.Second
	rateLimitConfig.MaxRequests = 10

	// 使用限流中间件
	r.Use(middleware.Check_RateLimit(rateLimitConfig))

	// 注册路由
	registerRoutes(r)

	// 创建 HTTP 服务器
	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	// 启动服务器（异步）
	go func() {
		fmt.Printf("🚀 %s is starting on http://localhost:8080\n", config.AppName)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server start failed: %v\n", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("\n🛑 Shutting down server...")

	// 优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v\n", err)
	}

	fmt.Println("✅ Server exited gracefully")
}

// initRedis 初始化 Redis 连接
func initRedis() *redis.Client {
	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	redisPassword := getEnv("REDIS_PASSWORD", "")
	redisDB := 0

	client := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       redisDB,
	})

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		log.Printf("⚠️  Redis connection failed: %v\n", err)
		log.Println("⚠️  Rate limiting will not work properly without Redis")
	} else {
		fmt.Println("✅ Redis connected successfully")
	}

	return client
}

// registerRoutes 注册所有路由
func registerRoutes(r *gin.Engine) {
	// 注册健康检查路由
	handler.Reg_HealthRoutes(r)

	// 可以在这里注册更多路由...
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
