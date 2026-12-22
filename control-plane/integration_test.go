package controlplane_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/iscexpo-dev/fluid-compute/control-plane/internal/agent"
	"github.com/iscexpo-dev/fluid-compute/control-plane/internal/api"
	"github.com/iscexpo-dev/fluid-compute/control-plane/internal/cluster"
)

const testToken = "0123456789abcdef0123456789abcdef"

func TestTwoClusterAgentsRegisterAndSchedulerSelectsBestFit(t *testing.T) {
	controlPlane := httptest.NewServer(api.NewServerWithConfig(api.Config{
		ClusterAgentToken: testToken,
		HeartbeatTTL:      time.Minute,
	}).Handler())
	defer controlPlane.Close()

	registrations := []cluster.Registration{
		{
			ID: "cluster-a", Name: "Cluster A", Region: "region-a", Endpoint: "https://cluster-a.example",
			Capabilities: []string{"linux-x86_64", "rust"},
			Capacity:     cluster.Capacity{CPUCapacityMilli: 4000, CPUAvailableMilli: 1000, MemoryCapacityBytes: 8 << 30, MemoryAvailableBytes: 2 << 30, MaxConcurrent: 100},
		},
		{
			ID: "cluster-b", Name: "Cluster B", Region: "region-a", Endpoint: "https://cluster-b.example",
			Capabilities: []string{"linux-x86_64", "rust"},
			Capacity:     cluster.Capacity{CPUCapacityMilli: 4000, CPUAvailableMilli: 3500, MemoryCapacityBytes: 8 << 30, MemoryAvailableBytes: 7 << 30, MaxConcurrent: 100},
		},
	}

	for _, registration := range registrations {
		worker, err := agent.New(agent.Config{
			ControlPlaneURL: controlPlane.URL,
			Token:           testToken,
			Registration:    registration,
			HTTPClient:      controlPlane.Client(),
		})
		if err != nil {
			t.Fatalf("create agent %s: %v", registration.ID, err)
		}
		if err := worker.Register(context.Background()); err != nil {
			t.Fatalf("register agent %s: %v", registration.ID, err)
		}
	}

	requestBody := []byte(`{"region":"region-a","cpu_request_milli":500,"memory_request_bytes":536870912,"required_capabilities":["linux-x86_64","rust"]}`)
	request, err := http.NewRequest(http.MethodPost, controlPlane.URL+"/v1/schedule", bytes.NewReader(requestBody))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer "+testToken)
	request.Header.Set("Content-Type", "application/json")
	response, err := controlPlane.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", response.StatusCode)
	}
	var decision struct {
		ClusterID          string `json:"cluster_id"`
		ReservationCreated bool   `json:"reservation_created"`
	}
	if err := json.NewDecoder(response.Body).Decode(&decision); err != nil {
		t.Fatal(err)
	}
	if decision.ClusterID != "cluster-b" {
		t.Fatalf("expected cluster-b, got %s", decision.ClusterID)
	}
	if decision.ReservationCreated {
		t.Fatal("selector must not claim a resource reservation")
	}
}
