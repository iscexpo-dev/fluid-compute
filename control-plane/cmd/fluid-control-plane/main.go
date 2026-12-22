package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/iscexpo-dev/fluid-compute/control-plane/internal/api"
)

func main() {
	addr := os.Getenv("FLUID_LISTEN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}

	heartbeatTTL := 45 * time.Second
	if configured := os.Getenv("FLUID_CLUSTER_HEARTBEAT_TTL"); configured != "" {
		parsed, err := time.ParseDuration(configured)
		if err != nil || parsed <= 0 {
			slog.Error("invalid FLUID_CLUSTER_HEARTBEAT_TTL", "value", configured)
			os.Exit(2)
		}
		heartbeatTTL = parsed
	}
	clusterToken := os.Getenv("FLUID_CLUSTER_TOKEN")
	if clusterToken == "" {
		slog.Warn("FLUID_CLUSTER_TOKEN is not configured; cluster-agent and scheduler endpoints will reject requests")
	} else if len(clusterToken) < 32 {
		slog.Error("FLUID_CLUSTER_TOKEN must contain at least 32 characters")
		os.Exit(2)
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           api.NewServerWithConfig(api.Config{ClusterAgentToken: clusterToken, HeartbeatTTL: heartbeatTTL}).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		slog.Info("Fluid control plane listening", "address", addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("control plane failed", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		slog.Error("graceful shutdown failed", "error", err)
	}
}
