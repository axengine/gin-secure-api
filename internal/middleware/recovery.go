package middleware

import (
	"runtime/debug"

	"gin-secure-api/pkg/utils"

	"github.com/gin-gonic/gin"
)

func Check_Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				debug.PrintStack()
				utils.PanicResponse(c, "internal server error")
				c.Abort()
			}
		}()
		c.Next()
	}
}
