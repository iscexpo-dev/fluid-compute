package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/iscexpo-dev/fluid-compute/control-plane/internal/agent"
	"github.com/iscexpo-dev/fluid-compute/control-plane/internal/cluster"
)

func main() {
	config, err := loadConfig()
	if err != nil {
		slog.Error("invalid cluster agent configuration", "error", err)
		os.Exit(2)
	}
	config.OnHeartbeatError = func(err error) {
		slog.Warn("cluster heartbeat failed; the agent will retry on the next interval", "error", err)
	}
	worker, err := agent.New(config)
	if err != nil {
		slog.Error("initialize cluster agent", "error", err)
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	slog.Info("Fluid cluster agent starting", "cluster_id", config.Registration.ID, "region", config.Registration.Region)
	if err := worker.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		slog.Error("cluster agent stopped", "error", err)
		os.Exit(1)
	}
}

func loadConfig() (agent.Config, error) {
	get := func(name string) (string, error) {
		value := strings.TrimSpace(os.Getenv(name))
		if value == "" {
			return "", fmt.Errorf("%s is required", name)
		}
		return value, nil
	}
	controlPlaneURL, err := get("FLUID_CONTROL_PLANE_URL")
	if err != nil {
		return agent.Config{}, err
	}
	token, err := get("FLUID_CLUSTER_TOKEN")
	if err != nil {
		return agent.Config{}, err
	}
	id, err := get("FLUID_CLUSTER_ID")
	if err != nil {
		return agent.Config{}, err
	}
	name, err := get("FLUID_CLUSTER_NAME")
	if err != nil {
		return agent.Config{}, err
	}
	region, err := get("FLUID_CLUSTER_REGION")
	if err != nil {
		return agent.Config{}, err
	}
	endpoint, err := get("FLUID_CLUSTER_ENDPOINT")
	if err != nil {
		return agent.Config{}, err
	}

	cpuCapacity, err := envInt64("FLUID_CLUSTER_CPU_CAPACITY_MILLI", 4000)
	if err != nil {
		return agent.Config{}, err
	}
	cpuAvailable, err := envInt64("FLUID_CLUSTER_CPU_AVAILABLE_MILLI", cpuCapacity)
	if err != nil {
		return agent.Config{}, err
	}
	memoryCapacity, err := envUint64("FLUID_CLUSTER_MEMORY_CAPACITY_BYTES", 8<<30)
	if err != nil {
		return agent.Config{}, err
	}
	memoryAvailable, err := envUint64("FLUID_CLUSTER_MEMORY_AVAILABLE_BYTES", memoryCapacity)
	if err != nil {
		return agent.Config{}, err
	}
	maxConcurrent, err := envUint32("FLUID_CLUSTER_MAX_CONCURRENT", 100)
	if err != nil {
		return agent.Config{}, err
	}
	interval, err := time.ParseDuration(envString("FLUID_CLUSTER_HEARTBEAT_INTERVAL", "15s"))
	if err != nil {
		return agent.Config{}, fmt.Errorf("parse FLUID_CLUSTER_HEARTBEAT_INTERVAL: %w", err)
	}

	capabilities := strings.Split(envString("FLUID_CLUSTER_CAPABILITIES", "linux-x86_64,rust"), ",")
	return agent.Config{
		ControlPlaneURL:   controlPlaneURL,
		Token:             token,
		HeartbeatInterval: interval,
		Registration: cluster.Registration{
			ID: id, Name: name, Region: region, Endpoint: endpoint, Capabilities: capabilities,
			Capacity: cluster.Capacity{
				CPUCapacityMilli: cpuCapacity, CPUAvailableMilli: cpuAvailable,
				MemoryCapacityBytes: memoryCapacity, MemoryAvailableBytes: memoryAvailable,
				MaxConcurrent: maxConcurrent,
			},
		},
	}, nil
}

func envString(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}

func envInt64(name string, fallback int64) (int64, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", name, err)
	}
	return parsed, nil
}

func envUint64(name string, fallback uint64) (uint64, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", name, err)
	}
	return parsed, nil
}

func envUint32(name string, fallback uint32) (uint32, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseUint(value, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", name, err)
	}
	return uint32(parsed), nil
}
