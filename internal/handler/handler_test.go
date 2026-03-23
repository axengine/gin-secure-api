package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"gin-secure-api/config"
	"gin-secure-api/pkg/utils"

	"github.com/gin-gonic/gin"
)

func TestHandle_Health(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.GET("/health", Handle_Health)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp utils.JSONResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if resp.Code != http.StatusOK {
		t.Errorf("expected code %d, got %d", http.StatusOK, resp.Code)
	}

	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatal("expected data to be a map")
	}

	if data["status"] != "ok" {
		t.Errorf("expected status ok, got %s", data["status"])
	}

	if data["app_name"] != config.AppName {
		t.Errorf("expected app_name %s, got %s", config.AppName, data["app_name"])
	}

	if resp.RequestID == "" {
		t.Error("expected request_id to be set")
	}
}

func TestHandle_Error(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("request_id", "test-id")
		c.Next()
	})
	r.GET("/error", Handle_Error)

	req := httptest.NewRequest(http.MethodGet, "/error", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var resp utils.JSONResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if resp.Message != "this is a test error" {
		t.Errorf("expected message 'this is a test error', got %s", resp.Message)
	}
}

func TestHandle_Panic(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("request_id", "test-id")
		c.Next()
	})
	r.GET("/panic", Handle_Panic)

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	w := httptest.NewRecorder()

	defer func() {
		if r := recover(); r != nil {
			t.Log("panic was recovered as expected in actual middleware usage")
		}
	}()

	r.ServeHTTP(w, req)
}
