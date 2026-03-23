package utils

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestNewJSONResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		code       int
		message    string
		data       interface{}
		expectCode int
		expectMsg  string
	}{
		{
			name:       "success response",
			code:       http.StatusOK,
			message:    "success",
			data:       map[string]string{"key": "value"},
			expectCode: http.StatusOK,
			expectMsg:  "success",
		},
		{
			name:       "error response",
			code:       http.StatusBadRequest,
			message:    "bad request",
			data:       nil,
			expectCode: http.StatusBadRequest,
			expectMsg:  "bad request",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Set("request_id", "test-request-id")

			resp := NewJSONResponse(c, tt.code, tt.message, tt.data)

			if resp.RequestID != "test-request-id" {
				t.Errorf("expected request_id test-request-id, got %s", resp.RequestID)
			}
			if resp.Code != tt.expectCode {
				t.Errorf("expected code %d, got %d", tt.expectCode, resp.Code)
			}
			if resp.Message != tt.expectMsg {
				t.Errorf("expected message %s, got %s", tt.expectMsg, resp.Message)
			}
		})
	}
}

func TestSetRequestID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("generates new request id when not provided", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		c.Request = req

		requestID := SetRequestID(c)

		if requestID == "" {
			t.Error("expected non-empty request id")
		}
		if c.GetString("request_id") != requestID {
			t.Error("request id not set in context")
		}
	})

	t.Run("uses provided request id", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("X-Request-ID", "custom-request-id")
		c.Request = req

		requestID := SetRequestID(c)

		if requestID != "custom-request-id" {
			t.Errorf("expected custom-request-id, got %s", requestID)
		}
	})
}

func TestSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set("request_id", "test-id")
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	c.Request = req

	Success(c, map[string]string{"status": "ok"})

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	body := w.Body.String()
	if body == "" {
		t.Error("expected non-empty body")
	}
}

func TestError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set("request_id", "test-id")
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	c.Request = req

	Error(c, http.StatusBadRequest, "test error")

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	body := w.Body.String()
	if body == "" {
		t.Error("expected non-empty body")
	}
}
