package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"backend/config"
	"backend/rateLimiter"
	"backend/service"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		slog.Error("server stopped with an error", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return errors.New("could not load .env")
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	limiter, err := rateLimiter.New(cfg.RedisURL, cfg.RateLimitRequests, cfg.GlobalRateLimit, cfg.RateLimitWindow)
	if err != nil {
		return err
	}
	defer limiter.Close()
	groq := service.NewClient(cfg.APIKey, cfg.GroqModel)
	server := newServer(cfg, groq, limiter)

	serveErr := make(chan error, 1)
	go func() { serveErr <- server.ListenAndServe() }()
	slog.Info("starting HTTP server", "port", cfg.Port)
	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
		slog.Info("shutting down HTTP server")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		_ = server.Close()
		return fmt.Errorf("HTTP server shutdown: %w", err)
	}
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
