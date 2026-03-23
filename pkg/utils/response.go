package utils

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type JSONResponse struct {
	RequestID string      `json:"request_id"`
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data"`
}

func GenerateRequestID() string {
	return uuid.New().String()
}

func SuccessResponse(c *gin.Context, code int, message string, data interface{}) {
	requestID, _ := c.Get("request_id")
	c.JSON(code, JSONResponse{
		RequestID: requestID.(string),
		Code:      code,
		Message:   message,
		Data:      data,
	})
}

func ErrorResponse(c *gin.Context, code int, message string) {
	requestID, _ := c.Get("request_id")
	c.JSON(code, JSONResponse{
		RequestID: requestID.(string),
		Code:      code,
		Message:   message,
		Data:      nil,
	})
}
