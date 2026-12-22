package scheduler

import (
	"errors"
	"testing"
	"time"

	"github.com/iscexpo-dev/fluid-compute/control-plane/internal/cluster"
)

func candidate(id, region string, cpu int64, memory uint64, inFlight uint32, state cluster.State, heartbeat time.Time) cluster.Cluster {
	return cluster.Cluster{
		ID: id, Region: region, State: state, LastHeartbeat: heartbeat, Capabilities: []string{"linux-x86_64", "rust"},
		Capacity: cluster.Capacity{CPUCapacityMilli: 4000, CPUAvailableMilli: cpu, MemoryCapacityBytes: 8 << 30, MemoryAvailableBytes: memory, MaxConcurrent: 100, InFlight: inFlight},
	}
}

func TestSelectPrefersGreatestNormalizedHeadroom(t *testing.T) {
	now := time.Now().UTC()
	items := []cluster.Cluster{
		candidate("cluster-a", "region-a", 1000, 2<<30, 80, cluster.StateReady, now),
		candidate("cluster-b", "region-a", 3000, 6<<30, 10, cluster.StateReady, now),
	}
	decision, err := Select(items, Requirements{Region: "region-a", CPURequestMilli: 500, MemoryRequestBytes: 1 << 30, RequiredCapabilities: []string{"rust"}}, now, 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if decision.Cluster.ID != "cluster-b" {
		t.Fatalf("expected cluster-b, got %s", decision.Cluster.ID)
	}
}

func TestSelectExcludesStaleDrainingAndIncompatibleClusters(t *testing.T) {
	now := time.Now().UTC()
	items := []cluster.Cluster{
		candidate("stale", "region-a", 4000, 8<<30, 0, cluster.StateReady, now.Add(-time.Minute)),
		candidate("draining", "region-a", 4000, 8<<30, 0, cluster.StateDraining, now),
		candidate("wrong-region", "region-b", 4000, 8<<30, 0, cluster.StateReady, now),
		candidate("full", "region-a", 4000, 8<<30, 100, cluster.StateReady, now),
	}
	_, err := Select(items, Requirements{Region: "region-a", CPURequestMilli: 100, MemoryRequestBytes: 1, RequiredCapabilities: []string{"rust"}}, now, 30*time.Second)
	if !errors.Is(err, ErrNoCapacity) {
		t.Fatalf("expected ErrNoCapacity, got %v", err)
	}
}

func TestSelectRejectsMissingCapability(t *testing.T) {
	now := time.Now().UTC()
	items := []cluster.Cluster{candidate("cluster-a", "region-a", 4000, 8<<30, 0, cluster.StateReady, now)}
	_, err := Select(items, Requirements{CPURequestMilli: 100, MemoryRequestBytes: 1, RequiredCapabilities: []string{"windows"}}, now, 30*time.Second)
	if !errors.Is(err, ErrNoCapacity) {
		t.Fatalf("expected ErrNoCapacity, got %v", err)
	}
}

func TestSelectUsesStableIDForTies(t *testing.T) {
	now := time.Now().UTC()
	items := []cluster.Cluster{
		candidate("cluster-z", "region-a", 3000, 6<<30, 10, cluster.StateReady, now),
		candidate("cluster-a", "region-a", 3000, 6<<30, 10, cluster.StateReady, now),
	}
	decision, err := Select(items, Requirements{CPURequestMilli: 500, MemoryRequestBytes: 1 << 30}, now, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if decision.Cluster.ID != "cluster-a" {
		t.Fatalf("expected stable tie-break cluster-a, got %s", decision.Cluster.ID)
	}
}

func TestSelectSkipsMalformedCapacityWithoutPanicking(t *testing.T) {
	now := time.Now().UTC()
	item := candidate("cluster-invalid", "region-a", 0, 0, 0, cluster.StateReady, now)
	item.Capacity.CPUCapacityMilli = 0
	_, err := Select([]cluster.Cluster{item}, Requirements{CPURequestMilli: 1, MemoryRequestBytes: 1}, now, time.Minute)
	if !errors.Is(err, ErrNoCapacity) {
		t.Fatalf("expected ErrNoCapacity for malformed cluster capacity, got %v", err)
	}
}
