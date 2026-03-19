package utils

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewJSONResponse(t *testing.T) {
	resp := NewJSONResponse(200, "success", map[string]string{"key": "value"})

	assert.NotEmpty(t, resp.RequestID)
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "success", resp.Message)
	assert.NotNil(t, resp.Data)

	data, ok := resp.Data.(map[string]string)
	assert.True(t, ok)
	assert.Equal(t, "value", data["key"])
}

func TestJSONResponseSerialization(t *testing.T) {
	resp := NewJSONResponse(200, "test", nil)

	jsonData, err := json.Marshal(resp)
	assert.NoError(t, err)

	var decoded JSONResponse
	err = json.Unmarshal(jsonData, &decoded)
	assert.NoError(t, err)

	assert.Equal(t, resp.RequestID, decoded.RequestID)
	assert.Equal(t, resp.Code, decoded.Code)
	assert.Equal(t, resp.Message, decoded.Message)
}

func TestNewJSONResponse_UniqueRequestID(t *testing.T) {
	resp1 := NewJSONResponse(200, "success", nil)
	resp2 := NewJSONResponse(200, "success", nil)

	assert.NotEqual(t, resp1.RequestID, resp2.RequestID)
}

func TestNewJSONResponse_UUIDFormat(t *testing.T) {
	resp := NewJSONResponse(200, "success", nil)

	assert.Equal(t, 36, len(resp.RequestID))
}
