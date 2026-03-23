package middleware

import (
	"gin-secure-api/pkg/utils"

	"github.com/gin-gonic/gin"
)

func Check_RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		utils.SetRequestID(c)
		c.Next()
	}
}
