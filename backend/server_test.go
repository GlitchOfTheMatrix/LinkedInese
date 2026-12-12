package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"backend/config"
	"backend/rateLimiter"
	"backend/service"
)

func TestServerRoutes(t *testing.T) {
	const origin = "http://localhost:5173"
	limiter, err := rateLimiter.New("redis://127.0.0.1:6379", 10, 60, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = limiter.Close() })
	server := newServer(config.Config{AllowedOrigin: origin}, service.NewClient("test-key", "test-model"), limiter)
	for _, tt := range []struct {
		method, path, requestOrigin, allowOrigin string
		status                                   int
	}{
		{http.MethodGet, "/health", "", "", 200},
		{http.MethodGet, "/translate", "", "", 405},
		{http.MethodOptions, "/translate", origin, origin, 204},
		{http.MethodOptions, "/translate", "https://elsewhere.example", "", 204},
		{http.MethodPost, "/translate", origin, origin, 415},
	} {
		req := httptest.NewRequest(tt.method, tt.path, nil)
		req.Header.Set("Origin", tt.requestOrigin)
		res := httptest.NewRecorder()
		server.Handler.ServeHTTP(res, req)
		if allowed := res.Header().Get("Access-Control-Allow-Origin"); res.Code != tt.status || allowed != tt.allowOrigin {
			t.Errorf("%s %s from %q produced status %d and allow-origin %q", tt.method, tt.path, tt.requestOrigin, res.Code, allowed)
		}
		if tt.method == http.MethodPost && res.Header().Get("Access-Control-Expose-Headers") != "Retry-After" {
			t.Error("Retry-After is not available to the frontend")
		}
	}
}
