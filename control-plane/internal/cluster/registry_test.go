package cluster

import (
	"errors"
	"testing"
	"time"
)

func validRegistration(id string) Registration {
	return Registration{
		ID: id, Name: "Test cluster", Region: "region-a", Endpoint: "https://cluster.example",
		Capabilities: []string{"linux-x86_64", "rust"},
		Capacity:     Capacity{CPUCapacityMilli: 4000, CPUAvailableMilli: 3000, MemoryCapacityBytes: 8 << 30, MemoryAvailableBytes: 6 << 30, MaxConcurrent: 100},
	}
}

func TestRegisterAndListAreDeterministic(t *testing.T) {
	registry := NewMemoryRegistry()
	now := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	if _, err := registry.Register(validRegistration("cluster-b"), now); err != nil {
		t.Fatal(err)
	}
	if _, err := registry.Register(validRegistration("cluster-a"), now); err != nil {
		t.Fatal(err)
	}
	items := registry.List()
	if len(items) != 2 || items[0].ID != "cluster-a" || items[1].ID != "cluster-b" {
		t.Fatalf("unexpected list order: %#v", items)
	}
}

func TestRegisterRejectsDuplicate(t *testing.T) {
	registry := NewMemoryRegistry()
	now := time.Now().UTC()
	if _, err := registry.Register(validRegistration("cluster-a"), now); err != nil {
		t.Fatal(err)
	}
	if _, err := registry.Register(validRegistration("cluster-a"), now); !errors.Is(err, ErrAlreadyExists) {
		t.Fatalf("expected ErrAlreadyExists, got %v", err)
	}
}

func TestHeartbeatUpdatesCapacityAndState(t *testing.T) {
	registry := NewMemoryRegistry()
	now := time.Now().UTC()
	if _, err := registry.Register(validRegistration("cluster-a"), now); err != nil {
		t.Fatal(err)
	}
	capacity := validRegistration("cluster-a").Capacity
	capacity.CPUAvailableMilli = 1200
	updated, err := registry.Heartbeat("cluster-a", Heartbeat{State: StateDraining, Capacity: capacity}, now.Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if updated.State != StateDraining || updated.Capacity.CPUAvailableMilli != 1200 {
		t.Fatalf("heartbeat not applied: %#v", updated)
	}
}

func TestHeartbeatRejectsUnknownCluster(t *testing.T) {
	registry := NewMemoryRegistry()
	capacity := validRegistration("cluster-a").Capacity
	_, err := registry.Heartbeat("missing", Heartbeat{State: StateReady, Capacity: capacity}, time.Now())
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestIsFreshRejectsStaleAndFutureHeartbeat(t *testing.T) {
	now := time.Now().UTC()
	item := Cluster{LastHeartbeat: now.Add(-5 * time.Second)}
	if !IsFresh(item, now, 10*time.Second) {
		t.Fatal("expected recent heartbeat to be fresh")
	}
	if IsFresh(item, now, time.Second) {
		t.Fatal("expected old heartbeat to be stale")
	}
	item.LastHeartbeat = now.Add(time.Second)
	if IsFresh(item, now, 10*time.Second) {
		t.Fatal("future heartbeat must be rejected")
	}
}

func TestValidateRegistrationRejectsInvalidEndpoint(t *testing.T) {
	input := validRegistration("cluster-a")
	input.Endpoint = "file:///etc/passwd"
	if err := ValidateRegistration(input); err == nil {
		t.Fatal("expected endpoint validation error")
	}
}
