package server_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/artsgoz/artsgoz-backend/internal/server"
)

func TestHealth(t *testing.T) {
	engine := server.New(gin.TestMode)
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()

	engine.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if response.Header().Get("X-Request-ID") == "" {
		t.Fatal("X-Request-ID header is empty")
	}
}

func TestHealthAndReadinessEndpoints(t *testing.T) {
	engine := server.New(gin.TestMode)
	dbUp := true
	server.RegisterReadiness(engine, func(context.Context) error {
		if !dbUp {
			return errors.New("db down")
		}
		return nil
	})

	get := func(path string) int {
		response := httptest.NewRecorder()
		engine.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		return response.Code
	}
	for _, path := range []string{"/health", "/ready"} {
		if code := get(path); code != http.StatusOK {
			t.Fatalf("GET %s = %d, want 200", path, code)
		}
	}

	dbUp = false
	if code := get("/ready"); code != http.StatusServiceUnavailable {
		t.Fatalf("GET /ready with db down = %d, want 503", code)
	}
	if code := get("/health"); code != http.StatusOK {
		t.Fatalf("liveness should not depend on the database, got %d", code)
	}
}
