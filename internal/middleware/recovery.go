package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"gin-secure-api/pkg/utils"
)

// Check_Recovery 全局错误处理中间件，捕获所有 panic 并返回格式化的 JSONResponse
func Check_Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// 记录错误信息和堆栈跟踪
				stackTrace := string(debug.Stack())
				
				// 打印错误日志（生产环境可以替换为结构化日志）
				fmt.Printf("[PANIC RECOVERED] Error: %v\n", err)
				fmt.Printf("[STACK TRACE]\n%s\n", stackTrace)

				// 返回统一的错误响应
				c.AbortWithStatusJSON(http.StatusInternalServerError, utils.NewJSONResponse(
					http.StatusInternalServerError,
					"internal server error",
					nil,
				))
			}
		}()

		c.Next()
	}
}
