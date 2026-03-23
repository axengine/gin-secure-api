package utils

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// JSONResponse 统一的 API 响应结构体
type JSONResponse struct {
	Code       int         `json:"code"`
	Message    string      `json:"message"`
	Data       interface{} `json:"data,omitempty"`
	RequestID  string      `json:"request_id"`
}

// NewJSONResponse 创建一个新的 JSONResponse，自动生成 request_id
func NewJSONResponse(code int, message string, data interface{}) JSONResponse {
	return JSONResponse{
		Code:      code,
		Message:   message,
		Data:      data,
		RequestID: uuid.New().String(),
	}
}

// Success 返回成功响应
func Success(c *gin.Context, data interface{}) {
	resp := NewJSONResponse(200, "success", data)
	c.JSON(200, resp)
}

// Error 返回错误响应
func Error(c *gin.Context, code int, message string) {
	resp := NewJSONResponse(code, message, nil)
	c.JSON(code, resp)
}

// ErrorWithData 返回带数据的错误响应
func ErrorWithData(c *gin.Context, code int, message string, data interface{}) {
	resp := NewJSONResponse(code, message, data)
	c.JSON(code, resp)
}
