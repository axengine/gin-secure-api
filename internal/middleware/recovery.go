package middleware

import (
	"fmt"
	"gin-secure-api/pkg/utils"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
)

func Check_Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				stack := debug.Stack()
				fmt.Printf("[PANIC RECOVERED] %v\n%s\n", err, stack)

				utils.Error(c, http.StatusInternalServerError, fmt.Sprintf("internal server error: %v", err))
				c.Abort()
			}
		}()
		c.Next()
	}
}
