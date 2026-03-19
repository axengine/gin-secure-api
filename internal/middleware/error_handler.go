package middleware

import (
	"net/http"

	"gin-secure-api/pkg/utils"

	"github.com/gin-gonic/gin"
)

func Check_ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				response := utils.NewJSONResponse(
					http.StatusInternalServerError,
					"Internal Server Error",
					nil,
				)
				c.JSON(http.StatusInternalServerError, response)
				c.Abort()
			}
		}()

		c.Next()
	}
}
