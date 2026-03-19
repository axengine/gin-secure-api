package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"gin-secure-api/pkg/utils"
)

func Check_Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				debug.PrintStack()
				
				errorMsg := fmt.Sprintf("internal server error: %v", err)
				utils.Error(c, http.StatusInternalServerError, errorMsg)
				c.Abort()
			}
		}()
		c.Next()
	}
}
