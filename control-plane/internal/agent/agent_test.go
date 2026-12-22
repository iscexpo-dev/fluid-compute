package agent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/iscexpo-dev/fluid-compute/control-plane/internal/cluster"
)

func TestAgentRegistersAndHeartbeatsWithBearerToken(t *testing.T) {
	var registerCalls, heartbeatCalls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer 0123456789abcdef0123456789abcdef" {
			t.Errorf("missing bearer token")
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/clusters/register":
			registerCalls++
			var input cluster.Registration
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
				t.Fatal(err)
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"cluster-a"}`))
		case "/v1/clusters/cluster-a/heartbeat":
			heartbeatCalls++
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":"cluster-a"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	input := cluster.Registration{ID: "cluster-a", Name: "Cluster A", Region: "region-a", Endpoint: "https://cluster-a.example", Capabilities: []string{"linux-x86_64"}, Capacity: cluster.Capacity{CPUCapacityMilli: 2000, CPUAvailableMilli: 1800, MemoryCapacityBytes: 4 << 30, MemoryAvailableBytes: 3 << 30, MaxConcurrent: 32}}
	agent, err := New(Config{ControlPlaneURL: server.URL, Token: "0123456789abcdef0123456789abcdef", Registration: input, HTTPClient: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	if err := agent.Register(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := agent.Heartbeat(context.Background()); err != nil {
		t.Fatal(err)
	}
	if registerCalls != 1 || heartbeatCalls != 1 {
		t.Fatalf("unexpected calls: register=%d heartbeat=%d", registerCalls, heartbeatCalls)
	}
}

func TestAgentRequiresToken(t *testing.T) {
	_, err := New(Config{ControlPlaneURL: "http://127.0.0.1:8080", Registration: cluster.Registration{}})
	if err == nil {
		t.Fatal("expected token validation error")
	}
}

func TestAgentTreatsRegistrationConflictAsExistingCluster(t *testing.T) {
	var heartbeatCalls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/clusters/register" {
			http.Error(w, "already exists", http.StatusConflict)
			return
		}
		if r.URL.Path == "/v1/clusters/cluster-a/heartbeat" {
			heartbeatCalls++
			w.WriteHeader(http.StatusOK)
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()
	input := cluster.Registration{ID: "cluster-a", Name: "Cluster A", Region: "region-a", Endpoint: "https://cluster-a.example", Capabilities: []string{"linux-x86_64"}, Capacity: cluster.Capacity{CPUCapacityMilli: 2000, CPUAvailableMilli: 1800, MemoryCapacityBytes: 4 << 30, MemoryAvailableBytes: 3 << 30, MaxConcurrent: 32}}
	agent, err := New(Config{ControlPlaneURL: server.URL, Token: "0123456789abcdef0123456789abcdef", Registration: input, HeartbeatInterval: time.Second, HTTPClient: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	if err := agent.Register(context.Background()); err != nil {
		t.Fatal(err)
	}
	if heartbeatCalls != 1 {
		t.Fatalf("expected heartbeat after conflict, got %d", heartbeatCalls)
	}
}
