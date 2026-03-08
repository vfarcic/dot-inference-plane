package main

import (
	"context"
	"embed"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/vfarcic/dot-inference-plane/api/internal/catalog"
	"github.com/vfarcic/dot-inference-plane/api/internal/config"
	"github.com/vfarcic/dot-inference-plane/api/internal/handler"
	"github.com/vfarcic/dot-inference-plane/api/internal/k8s"
	"github.com/vfarcic/dot-inference-plane/api/internal/middleware"
	"github.com/vfarcic/dot-inference-plane/api/internal/sse"
)

//go:embed dist/*
var uiAssets embed.FS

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

	hfClient := catalog.NewHFClient()
	catalogHandler := handler.NewCatalog(hfClient)

	schemaHandler := handler.NewSchema(k8sClient)
	clusterHandler := handler.NewClusterHandler(k8sClient)
	providerHandler := handler.NewProviderHandler(k8sClient)
	modelHandler := handler.NewModelHandler(k8sClient)

	// SSE broadcaster
	broadcaster := sse.NewBroadcaster()
	eventsHandler := handler.NewEvents(broadcaster)

	// Start cluster watcher goroutine
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		watchCh, err := k8sClient.WatchCR(ctx, "devopstoolkit.ai", "v2", "clusters")
		if err != nil {
			slog.Warn("failed to start cluster watcher, SSE events will not be available", "error", err)
			return
		}
		slog.Info("cluster watcher started")
		for event := range watchCh {
			broadcaster.Publish("cluster", event)
		}
		slog.Info("cluster watcher stopped")
	}()

	// Start model watcher goroutine
	go func() {
		watchCh, err := k8sClient.WatchCR(ctx, "inference.devopstoolkit.ai", "v1alpha1", "llminferences")
		if err != nil {
			slog.Warn("failed to start model watcher, SSE events will not be available", "error", err)
			return
		}
		slog.Info("model watcher started")
		for event := range watchCh {
			broadcaster.Publish("model", event)
		}
		slog.Info("model watcher stopped")
	}()

	// Start provider watcher goroutines (one per cloud type)
	type providerWatch struct {
		typeName string
		group    string
		version  string
	}
	for _, pw := range []providerWatch{
		{"aws", "aws.m.upbound.io", "v1beta1"},
		{"gcp", "gcp.m.upbound.io", "v1beta1"},
		{"azure", "azure.m.upbound.io", "v1beta1"},
	} {
		pw := pw
		go func() {
			watchCh, err := k8sClient.WatchCR(ctx, pw.group, pw.version, "clusterproviderconfigs")
			if err != nil {
				slog.Warn("failed to start provider watcher, SSE events will not be available", "type", pw.typeName, "error", err)
				return
			}
			slog.Info("provider watcher started", "type", pw.typeName)
			for event := range watchCh {
				broadcaster.Publish("provider", event)
			}
			slog.Info("provider watcher stopped", "type", pw.typeName)
		}()
	}

	// API sub-mux (auth-protected)
	apiMux := http.NewServeMux()
	apiMux.HandleFunc("GET /api/v1/catalog", catalogHandler.List)
	apiMux.HandleFunc("GET /api/v1/catalog/{id...}", catalogHandler.Get)
	apiMux.HandleFunc("GET /api/v1/schemas/{group}/{version}/{resource}", schemaHandler.Get)
	apiMux.HandleFunc("GET /api/v1/namespaces", clusterHandler.Namespaces)
	apiMux.HandleFunc("GET /api/v1/compositions/{group}/{version}/{kind}", clusterHandler.Compositions)
	apiMux.HandleFunc("GET /api/v1/clusters", clusterHandler.List)
	apiMux.HandleFunc("POST /api/v1/clusters", clusterHandler.Create)
	apiMux.HandleFunc("GET /api/v1/clusters/{namespace}/{name}", clusterHandler.Get)
	apiMux.HandleFunc("DELETE /api/v1/clusters/{namespace}/{name}", clusterHandler.Delete)
	apiMux.HandleFunc("GET /api/v1/providers", providerHandler.List)
	apiMux.HandleFunc("POST /api/v1/providers", providerHandler.Create)
	apiMux.HandleFunc("DELETE /api/v1/providers/{name}", providerHandler.Delete)
	apiMux.HandleFunc("GET /api/v1/models", modelHandler.List)
	apiMux.HandleFunc("POST /api/v1/models", modelHandler.Create)
	apiMux.HandleFunc("GET /api/v1/models/{namespace}/{name}", modelHandler.Get)
	apiMux.HandleFunc("DELETE /api/v1/models/{namespace}/{name}", modelHandler.Delete)
	apiMux.HandleFunc("GET /api/v1/events", eventsHandler.Stream)

	// UI assets
	uiFS, err := fs.Sub(uiAssets, "dist")
	if err != nil {
		slog.Error("failed to create UI filesystem", "error", err)
		os.Exit(1)
	}
	uiHandler := handler.NewUI(uiFS)

	// Main mux: health endpoints (no auth), API (auth), UI (no auth)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", health.Liveness)
	mux.HandleFunc("GET /readyz", health.Readiness)
	mux.Handle("/api/", middleware.Auth(tokenProvider)(apiMux))
	mux.Handle("/", uiHandler)

	// Apply logging middleware to everything
	stack := middleware.Logging(mux)

	srv := &http.Server{
		Addr:         cfg.Addr(),
		Handler:      stack,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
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
