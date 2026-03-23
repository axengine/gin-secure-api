package utils

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"net/http"
)

type JSONResponse struct {
	RequestID string      `json:"request_id"`
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
}

func NewJSONResponse(c *gin.Context, code int, message string, data interface{}) JSONResponse {
	requestID := c.GetString("request_id")
	if requestID == "" {
		requestID = uuid.New().String()
	}
	return JSONResponse{
		RequestID: requestID,
		Code:      code,
		Message:   message,
		Data:      data,
	}
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, NewJSONResponse(c, http.StatusOK, "success", data))
}

func Error(c *gin.Context, code int, message string) {
	c.JSON(code, NewJSONResponse(c, code, message, nil))
}

func SetRequestID(c *gin.Context) string {
	requestID := c.GetHeader("X-Request-ID")
	if requestID == "" {
		requestID = uuid.New().String()
	}
	c.Set("request_id", requestID)
	c.Header("X-Request-ID", requestID)
	return requestID
}
