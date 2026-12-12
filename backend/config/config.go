package config

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	APIKey            string
	GroqModel         string
	RedisURL          string
	Port              string
	RateLimitRequests int
	GlobalRateLimit   int
	RateLimitWindow   time.Duration
	AllowedOrigin     string
	TrustedProxies    []netip.Prefix
}

func Load() (Config, error) {
	cfg := Config{
		APIKey:        strings.TrimSpace(os.Getenv("GROQ_API_KEY")),
		GroqModel:     strings.TrimSpace(os.Getenv("GROQ_MODEL")),
		RedisURL:      strings.TrimSpace(os.Getenv("UPSTASH_REDIS_URL")),
		AllowedOrigin: strings.TrimSpace(os.Getenv("ALLOWED_ORIGIN")),
	}
	if cfg.APIKey == "" {
		return Config{}, errors.New("GROQ_API_KEY is required")
	}
	if cfg.GroqModel == "" {
		cfg.GroqModel = "openai/gpt-oss-20b"
	}
	if cfg.RedisURL == "" {
		return Config{}, errors.New("UPSTASH_REDIS_URL is required")
	}
	port, err := readInt("PORT", 8080, 65535)
	if err != nil {
		return Config{}, err
	}
	cfg.Port = strconv.Itoa(port)
	cfg.RateLimitRequests, err = readInt("RATE_LIMIT_REQUESTS", 10, 1000000)
	if err != nil {
		return Config{}, err
	}
	cfg.GlobalRateLimit, err = readInt("GLOBAL_RATE_LIMIT_REQUESTS", 60, 1000000)
	if err != nil {
		return Config{}, err
	}
	window, err := readInt("RATE_LIMIT_WINDOW_SECONDS", 60, 86400)
	if err != nil {
		return Config{}, err
	}
	cfg.RateLimitWindow = time.Duration(window) * time.Second
	if cfg.AllowedOrigin != "" && !validOrigin(cfg.AllowedOrigin) {
		return Config{}, errors.New("ALLOWED_ORIGIN must be a single HTTP or HTTPS origin, such as http://localhost:5173")
	}
	if value := strings.TrimSpace(os.Getenv("TRUSTED_PROXY_CIDRS")); value != "" {
		for cidr := range strings.SplitSeq(value, ",") {
			prefix, err := netip.ParsePrefix(strings.TrimSpace(cidr))
			if err != nil || prefix.Bits() == 0 || prefix.Addr().Is4In6() {
				return Config{}, errors.New("TRUSTED_PROXY_CIDRS must contain specific IPv4 or IPv6 CIDRs")
			}
			cfg.TrustedProxies = append(cfg.TrustedProxies, prefix.Masked())
		}
	}
	return cfg, nil
}

func readInt(name string, fallback, max int) (int, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 1 || n > max {
		return 0, fmt.Errorf("%s must be an integer from 1 to %d", name, max)
	}
	return n, nil
}

func validOrigin(value string) bool {
	origin, err := url.Parse(value)
	return err == nil && (origin.Scheme == "http" || origin.Scheme == "https") &&
		origin.Hostname() != "" && origin.User == nil && value == origin.Scheme+"://"+origin.Host
}
