package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/vfarcic/dot-inference-plane/api/internal/config"
	"github.com/vfarcic/dot-inference-plane/api/internal/handler"
	"github.com/vfarcic/dot-inference-plane/api/internal/k8s"
	"github.com/vfarcic/dot-inference-plane/api/internal/middleware"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	cfg := config.Load()

	// Initialize Kubernetes client
	k8sClient, err := k8s.NewClient()
	if err != nil {
		slog.Error("failed to initialize kubernetes client", "error", err)
		os.Exit(1)
	}
	slog.Info("kubernetes client initialized")

	// Build token provider for auth middleware
	tokenProvider := middleware.NewTokenProvider(
		k8sClient,
		cfg.Namespace,
		cfg.AdminTokenSecretName,
		cfg.AdminTokenSecretKey,
		cfg.AdminToken,
	)

	// Set up handlers
	health := handler.NewHealth(k8sClient)

	// Build router
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", health.Liveness)
	mux.HandleFunc("GET /readyz", health.Readiness)

	// Apply middleware stack: logging -> auth -> router
	authMiddleware := middleware.Auth(tokenProvider, "/healthz", "/readyz")
	stack := middleware.Logging(authMiddleware(mux))

	srv := &http.Server{
		Addr:         cfg.Addr(),
		Handler:      stack,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		slog.Info("server starting", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down server")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("server shutdown error", "error", err)
		os.Exit(1)
	}
	slog.Info("server stopped")
}
