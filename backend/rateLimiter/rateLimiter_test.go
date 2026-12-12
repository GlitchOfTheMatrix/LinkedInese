package rateLimiter

import (
	"context"
	"crypto/rand"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRedisQuotas(t *testing.T) {
	redisURL := os.Getenv("TEST_REDIS_URL")
	if redisURL == "" {
		t.Skip("set TEST_REDIS_URL to a disposable Redis instance")
	}

	const (
		ipA = "192.0.2.1"
		ipB = "192.0.2.2"
		ipC = "192.0.2.3"
	)
	limiter, err := New(redisURL, 3, 4, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	limiter.prefix = keyPrefix + "test:" + rand.Text() + ":"
	keys := []string{limiter.prefix + "global", limiter.prefix + "ip:" + ipA, limiter.prefix + "ip:" + ipB, limiter.prefix + "ip:" + ipC}
	t.Cleanup(func() { _ = limiter.Close() })
	if err := limiter.Ping(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = limiter.client.Del(ctx, keys...).Err()
	})

	var admitted atomic.Int32
	var workers sync.WaitGroup
	for range 24 {
		workers.Go(func() {
			retry, err := limiter.Allow(t.Context(), ipA)
			if err != nil {
				t.Errorf("checking per-IP quota: %v", err)
			} else if retry == 0 {
				admitted.Add(1)
			}
		})
	}
	workers.Wait()
	if got := admitted.Load(); got != 3 {
		t.Fatalf("admitted %d concurrent requests for one IP, want 3", got)
	}
	if retry, err := limiter.Allow(t.Context(), ipB); err != nil || retry != 0 {
		t.Fatalf("denied requests consumed global quota (retry %v, error %v)", retry, err)
	}
	if retry, err := limiter.Allow(t.Context(), ipC); err != nil || retry <= 0 || retry > limiter.window {
		t.Fatalf("global quota did not return a valid retry time (retry %v, error %v)", retry, err)
	}

	if err := limiter.client.Del(t.Context(), keys...).Err(); err != nil {
		t.Fatal(err)
	}
	limiter.window = 300 * time.Millisecond
	for range 3 {
		if retry, err := limiter.Allow(t.Context(), ipA); err != nil || retry != 0 {
			t.Fatalf("fresh quota failed (retry %v, error %v)", retry, err)
		}
	}
	time.Sleep(limiter.window)
	if retry, err := limiter.Allow(t.Context(), ipA); err != nil || retry != 0 {
		t.Fatalf("quota did not reset (retry %v, error %v)", retry, err)
	}
}
