package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestReg_Routes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	Reg_Routes(r)

	routes := r.Routes()

	assert.True(t, len(routes) > 0, "Routes should be registered")

	healthRouteFound := false
	for _, route := range routes {
		if route.Path == "/health" && route.Method == http.MethodGet {
			healthRouteFound = true
			break
		}
	}
	assert.True(t, healthRouteFound, "GET /health route should be registered")
}

func TestHealthCheck(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	Reg_Routes(r)

	req, _ := http.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Service is healthy")
	assert.Contains(t, w.Body.String(), "request_id")
}

func TestAPIV1HealthCheck(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	Reg_Routes(r)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Service is healthy")
	assert.Contains(t, w.Body.String(), "request_id")
}
