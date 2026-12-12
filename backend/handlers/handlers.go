package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/netip"
	"strconv"
	"time"

	"backend/service"
)

func NewTranslateHandler(
	translate func(context.Context, string, string) (string, error),
	allow func(context.Context, string) (time.Duration, error),
	trustedProxies []netip.Prefix,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req, ok := readTranslateRequest(w, r)
		if !ok {
			return
		}

		retryAfter, err := allow(r.Context(), clientIP(r, trustedProxies))
		if r.Context().Err() != nil {
			return
		}
		if err != nil {
			slog.Warn("rate limiter unavailable")
			writeError(w, http.StatusServiceUnavailable, "translation is temporarily unavailable")
			return
		}
		if retryAfter > 0 {
			seconds := (retryAfter + time.Second - 1) / time.Second
			w.Header().Set("Retry-After", strconv.FormatInt(int64(seconds), 10))
			writeError(w, http.StatusTooManyRequests, "too many requests, try again later")
			return
		}

		result, err := translate(r.Context(), req.Text, req.Mode)
		if r.Context().Err() != nil {
			return
		}
		if err != nil {
			slog.Warn("translation provider failed", "error", err)
			switch {
			case errors.Is(err, context.DeadlineExceeded):
				writeError(w, http.StatusGatewayTimeout, "the translation provider took too long")
			case errors.Is(err, service.ErrUnavailable):
				writeError(w, http.StatusServiceUnavailable, "the translation provider is temporarily unavailable")
			default:
				writeError(w, http.StatusBadGateway, "the translation provider failed")
			}
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"result": result})
	}
}

func HealthHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func NewReadyHandler(checkRedis func(context.Context) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := checkRedis(r.Context()); err != nil {
			writeError(w, http.StatusServiceUnavailable, "rate limiter is unavailable")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	}
}
