package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	t.Setenv("GROQ_API_KEY", "test-key")
	t.Setenv("UPSTASH_REDIS_URL", "redis://127.0.0.1:6379")
	for _, name := range []string{"PORT", "GROQ_MODEL", "RATE_LIMIT_REQUESTS", "GLOBAL_RATE_LIMIT_REQUESTS", "RATE_LIMIT_WINDOW_SECONDS", "ALLOWED_ORIGIN", "TRUSTED_PROXY_CIDRS"} {
		t.Setenv(name, "")
	}
	cfg, err := Load()
	if err != nil || cfg.Port != "8080" || cfg.GroqModel != "openai/gpt-oss-20b" ||
		cfg.RateLimitRequests != 10 || cfg.GlobalRateLimit != 60 || cfg.RateLimitWindow != time.Minute {
		t.Fatalf("unexpected defaults: %+v (%v)", cfg, err)
	}

	for _, tt := range []struct{ name, value string }{
		{"GROQ_API_KEY", ""},
		{"UPSTASH_REDIS_URL", ""},
		{"PORT", "65536"},
		{"RATE_LIMIT_REQUESTS", "0"},
		{"GLOBAL_RATE_LIMIT_REQUESTS", "typo"},
		{"RATE_LIMIT_WINDOW_SECONDS", "-1"},
		{"ALLOWED_ORIGIN", "https://example.com/path"},
		{"TRUSTED_PROXY_CIDRS", "0.0.0.0/0"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(tt.name, tt.value)
			if _, err := Load(); err == nil || !strings.Contains(err.Error(), tt.name) {
				t.Fatalf("expected a validation error for %s, got %v", tt.name, err)
			}
		})
	}
}
