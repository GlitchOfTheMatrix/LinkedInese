package main

import (
	"net/http"
	"time"

	"backend/config"
	"backend/handlers"
	"backend/rateLimiter"
	"backend/service"
)

func newServer(cfg config.Config, groq *service.Client, limiter *rateLimiter.Limiter) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handlers.HealthHandler)
	mux.HandleFunc("GET /ready", handlers.NewReadyHandler(limiter.Ping))
	mux.Handle("POST /translate", allowFrontend(cfg.AllowedOrigin,
		handlers.NewTranslateHandler(groq.Translate, limiter.Allow, cfg.TrustedProxies)))
	if cfg.AllowedOrigin != "" {
		mux.Handle("OPTIONS /translate", allowFrontend(cfg.AllowedOrigin, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})))
	}

	return &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
}

func allowFrontend(origin string, next http.Handler) http.Handler {
	if origin == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		headers := w.Header()
		headers.Add("Vary", "Origin")
		if r.Header.Get("Origin") == origin {
			headers.Set("Access-Control-Allow-Origin", origin)
			if r.Method == http.MethodOptions {
				headers.Set("Access-Control-Allow-Methods", http.MethodPost)
				headers.Set("Access-Control-Allow-Headers", "Content-Type")
			} else {
				headers.Set("Access-Control-Expose-Headers", "Retry-After")
			}
		}
		next.ServeHTTP(w, r)
	})
}
