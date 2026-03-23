package utils

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// TestNewJSONResponse 测试创建 JSONResponse
func TestNewJSONResponse(t *testing.T) {
	response := NewJSONResponse(200, "success", map[string]string{"key": "value"})

	assert.Equal(t, 200, response.Code)
	assert.Equal(t, "success", response.Message)
	assert.NotNil(t, response.Data)
	assert.NotEmpty(t, response.RequestID)
}

// TestNewJSONResponse_RequestID 测试 request_id 生成
func TestNewJSONResponse_RequestID(t *testing.T) {
	response1 := NewJSONResponse(200, "success", nil)
	response2 := NewJSONResponse(200, "success", nil)

	// 验证每次生成的 request_id 都不同
	assert.NotEqual(t, response1.RequestID, response2.RequestID)

	// 验证 request_id 是有效的 UUID 格式
	assert.Len(t, response1.RequestID, 36)
	assert.Len(t, response2.RequestID, 36)
}

// TestSuccess 测试 Success 函数
func TestSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	data := map[string]string{"message": "test data"}
	Success(c, data)

	assert.Equal(t, http.StatusOK, w.Code)

	var response JSONResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	assert.Equal(t, 200, response.Code)
	assert.Equal(t, "success", response.Message)
	assert.NotEmpty(t, response.RequestID)

	responseData, ok := response.Data.(map[string]interface{})
	assert.True(t, ok)
	assert.Equal(t, "test data", responseData["message"])
}

// TestError 测试 Error 函数
func TestError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	Error(c, http.StatusBadRequest, "invalid request")

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response JSONResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	assert.Equal(t, http.StatusBadRequest, response.Code)
	assert.Equal(t, "invalid request", response.Message)
	assert.NotEmpty(t, response.RequestID)
	assert.Nil(t, response.Data)
}

// TestErrorWithData 测试 ErrorWithData 函数
func TestErrorWithData(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	data := map[string]string{"field": "error detail"}
	ErrorWithData(c, http.StatusBadRequest, "validation failed", data)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response JSONResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	assert.Equal(t, http.StatusBadRequest, response.Code)
	assert.Equal(t, "validation failed", response.Message)
	assert.NotEmpty(t, response.RequestID)

	responseData, ok := response.Data.(map[string]interface{})
	assert.True(t, ok)
	assert.Equal(t, "error detail", responseData["field"])
}

// TestJSONResponse_Structure 测试 JSONResponse 结构
func TestJSONResponse_Structure(t *testing.T) {
	response := JSONResponse{
		Code:      200,
		Message:   "test",
		Data:      "test data",
		RequestID: "test-uuid-123",
	}

	// 转换为 JSON
	jsonBytes, err := json.Marshal(response)
	assert.NoError(t, err)

	// 验证 JSON 字段
	var result map[string]interface{}
	err = json.Unmarshal(jsonBytes, &result)
	assert.NoError(t, err)

	assert.Equal(t, float64(200), result["code"])
	assert.Equal(t, "test", result["message"])
	assert.Equal(t, "test data", result["data"])
	assert.Equal(t, "test-uuid-123", result["request_id"])
}

// TestJSONResponse_OmitEmptyData 测试 Data 字段为空时省略
func TestJSONResponse_OmitEmptyData(t *testing.T) {
	response := JSONResponse{
		Code:      200,
		Message:   "test",
		RequestID: "test-uuid-123",
		// Data 为空
	}

	jsonBytes, err := json.Marshal(response)
	assert.NoError(t, err)

	var result map[string]interface{}
	err = json.Unmarshal(jsonBytes, &result)
	assert.NoError(t, err)

	// Data 应该被省略
	_, exists := result["data"]
	assert.False(t, exists)
}
