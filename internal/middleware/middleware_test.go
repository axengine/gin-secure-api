package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCheck_Recovery(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("recovers from panic", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Set("request_id", "test-id")
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		c.Request = req

		recovery := Check_Recovery()
		recovery(c)

		c.Next()
	})

	t.Run("handles panic and returns error response", func(t *testing.T) {
		r := gin.New()
		r.Use(Check_Recovery())
		r.GET("/panic", func(c *gin.Context) {
			panic("test panic")
		})

		req := httptest.NewRequest(http.MethodGet, "/panic", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusInternalServerError {
			t.Errorf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
		}
	})
}

func TestCheck_RequestID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("sets request id in context", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		c.Request = req

		middleware := Check_RequestID()
		middleware(c)

		requestID := c.GetString("request_id")
		if requestID == "" {
			t.Error("expected request id to be set")
		}
	})

	t.Run("uses provided x-request-id header", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("X-Request-ID", "custom-id")
		c.Request = req

		middleware := Check_RequestID()
		middleware(c)

		requestID := c.GetString("request_id")
		if requestID != "custom-id" {
			t.Errorf("expected custom-id, got %s", requestID)
		}
	})
}
