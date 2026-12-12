package rateLimiter

import (
	"context"
	"errors"
	"net/url"
	"time"

	"github.com/redis/go-redis/v9"
)

const redisTimeout = 2 * time.Second

// Both counters use the same Redis Cluster hash slot so they can be checked together.
const keyPrefix = "linkedinese:{translate}:v1:"

// Each counter expires one window after its first admitted request.
var admitRequest = redis.NewScript(`
local ip = tonumber(redis.call('GET', KEYS[1]) or '0')
local global = tonumber(redis.call('GET', KEYS[2]) or '0')
local retry_ms = 0

if ip >= tonumber(ARGV[1]) then
  retry_ms = math.max(retry_ms, redis.call('PTTL', KEYS[1]), 1)
end
if global >= tonumber(ARGV[2]) then
  retry_ms = math.max(retry_ms, redis.call('PTTL', KEYS[2]), 1)
end
if retry_ms > 0 then
  return retry_ms
end

for _, key in ipairs(KEYS) do
  if redis.call('INCR', key) == 1 then
    redis.call('PEXPIRE', key, ARGV[3])
  end
end
return 0
`)

type Limiter struct {
	client *redis.Client
	prefix string
	perIP  int
	global int
	window time.Duration
}

func New(redisURL string, perIP, global int, window time.Duration) (*Limiter, error) {
	// A Redis URL can contain credentials, so keep parse errors out of logs.
	invalidURL := errors.New("UPSTASH_REDIS_URL must be a valid redis:// or rediss:// URL with a host")
	parsed, err := url.Parse(redisURL)
	if err != nil || (parsed.Scheme != "redis" && parsed.Scheme != "rediss") || parsed.Hostname() == "" {
		return nil, invalidURL
	}
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, invalidURL
	}
	opts.MaxRetries = -1
	opts.ContextTimeoutEnabled = true

	return &Limiter{client: redis.NewClient(opts), prefix: keyPrefix, perIP: perIP, global: global, window: window}, nil
}

// Allow returns zero when it admits a request, or the time until a retry may succeed.
func (l *Limiter) Allow(ctx context.Context, ip string) (time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, redisTimeout)
	defer cancel()

	keys := []string{l.prefix + "ip:" + ip, l.prefix + "global"}
	retryMillis, err := admitRequest.Run(ctx, l.client, keys, l.perIP, l.global, l.window.Milliseconds()).Int64()
	return time.Duration(retryMillis) * time.Millisecond, err
}

func (l *Limiter) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, redisTimeout)
	defer cancel()
	return l.client.Ping(ctx).Err()
}

func (l *Limiter) Close() error {
	return l.client.Close()
}
