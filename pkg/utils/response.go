package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type JSONResponse struct {
	RequestID string      `json:"request_id"`
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
}

func SuccessResponse(c *gin.Context, data interface{}) {
	requestID := c.GetString("request_id")
	if requestID == "" {
		requestID = GenerateUUID()
	}
	c.JSON(http.StatusOK, JSONResponse{
		RequestID: requestID,
		Code:      http.StatusOK,
		Message:   "success",
		Data:      data,
	})
}

func ErrorResponse(c *gin.Context, code int, message string) {
	requestID := c.GetString("request_id")
	if requestID == "" {
		requestID = GenerateUUID()
	}
	c.JSON(code, JSONResponse{
		RequestID: requestID,
		Code:      code,
		Message:   message,
	})
}

func PanicResponse(c *gin.Context, message string) {
	requestID := c.GetString("request_id")
	if requestID == "" {
		requestID = GenerateUUID()
	}
	c.JSON(http.StatusInternalServerError, JSONResponse{
		RequestID: requestID,
		Code:      http.StatusInternalServerError,
		Message:   message,
	})
}
