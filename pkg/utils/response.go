package utils

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type JSONResponse struct {
	RequestID string      `json:"request_id"`
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
}

func NewJSONResponse(code int, message string, data interface{}) *JSONResponse {
	return &JSONResponse{
		RequestID: uuid.New().String(),
		Code:      code,
		Message:   message,
		Data:      data,
	}
}

func Success(c *gin.Context, data interface{}) {
	resp := NewJSONResponse(200, "success", data)
	c.JSON(200, resp)
}

func Error(c *gin.Context, code int, message string) {
	resp := NewJSONResponse(code, message, nil)
	c.JSON(code, resp)
}

func ErrorWithData(c *gin.Context, code int, message string, data interface{}) {
	resp := NewJSONResponse(code, message, data)
	c.JSON(code, resp)
}
