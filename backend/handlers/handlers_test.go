package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"backend/service"
)

const validBody = `{"text":"sample post","mode":"translate"}`

func TestTranslateHandler(t *testing.T) {
	for _, tt := range []struct {
		name, body, contentType string
		limiterErr, groqErr     error
		retry                   time.Duration
		status, calls           int
	}{
		{name: "success", body: validBody, status: 200, calls: 1},
		{name: "wrong content type", body: validBody, contentType: "text/plain", status: 415},
		{name: "unknown field", body: `{"text":"sample","mode":"translate","other":1}`, status: 400},
		{name: "trailing JSON value", body: validBody + ` {}`, status: 400},
		{name: "trailing closing bracket", body: validBody + ` ]`, status: 400},
		{name: "oversized body", body: validBody + strings.Repeat(" ", maxBodyBytes), status: 413},
		{name: "blank text", body: `{"text":"  ","mode":"translate"}`, status: 400},
		{name: "oversized text", body: `{"text":"` + strings.Repeat("日", 4001) + `","mode":"translate"}`, status: 400},
		{name: "invalid mode", body: `{"text":"sample","mode":"other"}`, status: 400},
		{name: "rate limited", body: validBody, retry: 1100 * time.Millisecond, status: 429},
		{name: "Redis down", body: validBody, limiterErr: errors.New("redis offline"), status: 503},
		{name: "upstream down", body: validBody, groqErr: service.ErrUnavailable, status: 503, calls: 1},
		{name: "upstream timeout", body: validBody, groqErr: context.DeadlineExceeded, status: 504, calls: 1},
		{name: "upstream error", body: validBody, groqErr: errors.New("private upstream details"), status: 502, calls: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			limiterCalls, groqCalls := 0, 0
			handler := NewTranslateHandler(func(_ context.Context, text, mode string) (string, error) {
				groqCalls++
				if text != "sample post" || mode != "translate" {
					t.Fatalf("unexpected translation input %q, %q", text, mode)
				}
				return "some result", tt.groqErr
			}, func(_ context.Context, _ string) (time.Duration, error) {
				limiterCalls++
				return tt.retry, tt.limiterErr
			}, nil)

			req := httptest.NewRequest(http.MethodPost, "/translate", strings.NewReader(tt.body))
			req.ContentLength = -1 // Also exercise the size limit for chunked requests.
			req.Header.Set("Content-Type", "application/json; charset=utf-8")
			if tt.contentType != "" {
				req.Header.Set("Content-Type", tt.contentType)
			}
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != tt.status || groqCalls != tt.calls {
				t.Fatalf("got status %d and %d Groq calls, want %d and %d", res.Code, groqCalls, tt.status, tt.calls)
			}
			if tt.status < 500 && tt.status != 200 && tt.status != 429 && limiterCalls != 0 {
				t.Fatal("invalid input reached Redis")
			}
			if tt.status == 429 && res.Header().Get("Retry-After") != "2" {
				t.Fatalf("wrong Retry-After header: %q", res.Header().Get("Retry-After"))
			}
			if tt.status == 200 && res.Body.String() != "{\"result\":\"some result\"}\n" {
				t.Fatalf("unexpected successful response: %s", res.Body.String())
			}
			if strings.Contains(res.Body.String(), "private upstream details") {
				t.Fatal("upstream error details reached the caller")
			}
		})
	}
}

func TestClientIP(t *testing.T) {
	trusted := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/24")}
	for _, tt := range []struct {
		name, remote, want string
		forwarded          []string
	}{
		{name: "direct peer", remote: "203.0.113.4:9000", forwarded: []string{"198.51.100.3"}, want: "203.0.113.4"},
		{name: "trusted chain", remote: "10.0.0.1:9000", forwarded: []string{"198.51.100.3", "203.0.113.4, 10.0.0.2"}, want: "203.0.113.4"},
		{name: "malformed trusted chain", remote: "10.0.0.1:9000", forwarded: []string{"198.51.100.3, invalid"}, want: "10.0.0.1"},
		{name: "mapped IPv6 peer", remote: "[::ffff:203.0.113.4]:9000", want: "203.0.113.4"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/translate", nil)
			req.RemoteAddr = tt.remote
			req.Header["X-Forwarded-For"] = tt.forwarded
			if got := clientIP(req, trusted); got != tt.want {
				t.Fatalf("clientIP = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestReadinessRecovers(t *testing.T) {
	var redisErr error = errors.New("Redis offline")
	handler := NewReadyHandler(func(context.Context) error { return redisErr })
	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf("readiness with Redis offline = %d", res.Code)
	}
	redisErr = nil
	res = httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("readiness with Redis online = %d", res.Code)
	}
}
