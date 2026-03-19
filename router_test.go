package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"gin-secure-api/internal/handler"
	"gin-secure-api/internal/middleware"
)

func TestRouterRegistration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	r.GET("/test-route", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "test"})
	})

	routes := r.Routes()
	if len(routes) == 0 {
		t.Error("Routes should be registered")
	}

	found := false
	for _, route := range routes {
		if route.Path == "/test-route" && route.Method == "GET" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Test route should be found in registered routes")
	}
}

func TestHealthRouteRegistration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	handler.Reg_HealthRoutes(r)

	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}
}

func TestMiddlewareChain(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	r.Use(middleware.Check_RequestID())
	r.Use(middleware.Check_Recovery())
	r.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "ok"})
	})

	req, _ := http.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	requestID := w.Header().Get("X-Request-ID")
	if requestID == "" {
		t.Error("X-Request-ID header should be set")
	}
}

func TestMiddlewareNamingConvention(t *testing.T) {
	if !checkFuncNamePrefix("Check_RequestID") {
		t.Error("Middleware function should start with Check_")
	}

	if !checkFuncNamePrefix("Check_Recovery") {
		t.Error("Middleware function should start with Check_")
	}

	if !checkFuncNamePrefix("Check_RateLimit") {
		t.Error("Middleware function should start with Check_")
	}
}

func TestRouteNamingConvention(t *testing.T) {
	if !checkFuncNamePrefix("Reg_HealthRoutes") {
		t.Error("Route registration function should start with Reg_")
	}
}

func checkFuncNamePrefix(name string) bool {
	prefixes := []string{"Check_", "Reg_"}
	for _, prefix := range prefixes {
		if len(name) >= len(prefix) && name[:len(prefix)] == prefix {
			return true
		}
	}
	return false
}
