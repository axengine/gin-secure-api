package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"gin-secure-api/config"
)

func TestHandle_Health(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/health", Handle_Health)

	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	body := w.Body.String()
	if body == "" {
		t.Error("Response body should not be empty")
	}

	if !containsString(body, "request_id") {
		t.Error("Response should contain request_id field")
	}

	if !containsString(body, config.AppName) {
		t.Errorf("Response should contain app name %s", config.AppName)
	}
}

func TestReg_HealthRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	Reg_HealthRoutes(r)

	routes := r.Routes()
	found := false
	for _, route := range routes {
		if route.Path == "/health" && route.Method == "GET" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Health route should be registered")
	}
}

func containsString(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstring(s, substr))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
