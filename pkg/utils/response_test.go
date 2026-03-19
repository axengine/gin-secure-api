package utils

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestJSONResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("SuccessResponse should return correct format", func(t *testing.T) {
		r := gin.New()
		r.GET("/test", func(c *gin.Context) {
			c.Set("request_id", "test-request-id")
			SuccessResponse(c, map[string]string{"key": "value"})
		})

		req, _ := http.NewRequest("GET", "/test", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
		}

		body := w.Body.String()
		if !containsString(body, "request_id") {
			t.Error("Response should contain request_id field")
		}

		if !containsString(body, "test-request-id") {
			t.Error("Response should contain the request id value")
		}
	})

	t.Run("ErrorResponse should return correct format", func(t *testing.T) {
		r := gin.New()
		r.GET("/test", func(c *gin.Context) {
			c.Set("request_id", "test-request-id")
			ErrorResponse(c, http.StatusBadRequest, "bad request")
		})

		req, _ := http.NewRequest("GET", "/test", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status code %d, got %d", http.StatusBadRequest, w.Code)
		}

		body := w.Body.String()
		if !containsString(body, "request_id") {
			t.Error("Response should contain request_id field")
		}
	})

	t.Run("PanicResponse should return correct format", func(t *testing.T) {
		r := gin.New()
		r.GET("/test", func(c *gin.Context) {
			c.Set("request_id", "test-request-id")
			PanicResponse(c, "internal error")
		})

		req, _ := http.NewRequest("GET", "/test", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusInternalServerError {
			t.Errorf("Expected status code %d, got %d", http.StatusInternalServerError, w.Code)
		}

		body := w.Body.String()
		if !containsString(body, "request_id") {
			t.Error("Response should contain request_id field")
		}
	})
}

func containsString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
