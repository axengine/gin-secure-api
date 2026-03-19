package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCheck_Recovery(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("should recover from panic and return 500", func(t *testing.T) {
		r := gin.New()
		r.Use(Check_Recovery())
		r.GET("/panic", func(c *gin.Context) {
			panic("test panic")
		})

		req, _ := http.NewRequest("GET", "/panic", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusInternalServerError {
			t.Errorf("Expected status code %d, got %d", http.StatusInternalServerError, w.Code)
		}

		body := w.Body.String()
		if body == "" {
			t.Error("Response body should not be empty")
		}

		if !containsString(body, "request_id") {
			t.Error("Response should contain request_id field")
		}
	})

	t.Run("should pass through normal requests", func(t *testing.T) {
		r := gin.New()
		r.Use(Check_Recovery())
		r.GET("/normal", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "ok"})
		})

		req, _ := http.NewRequest("GET", "/normal", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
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
