package utils

import "github.com/google/uuid"

type JSONResponse struct {
	RequestID string      `json:"request_id"`
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
}

func GenerateRequestID() string {
	return uuid.New().String()
}

func NewJSONResponse(code int, message string, data interface{}) JSONResponse {
	return JSONResponse{
		RequestID: GenerateRequestID(),
		Code:      code,
		Message:   message,
		Data:      data,
	}
}
