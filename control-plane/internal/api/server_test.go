package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealth(t *testing.T) {
	response := httptest.NewRecorder()
	NewServer().Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", response.Code)
	}
}

func TestCreateAndListDeployment(t *testing.T) {
	server := NewServer().Handler()
	payload := []byte(`{"project":"demo","function":"api","revision":"rev-1","target":"x86_64-unknown-linux-gnu"}`)
	created := httptest.NewRecorder()
	server.ServeHTTP(created, httptest.NewRequest(http.MethodPost, "/v1/deployments", bytes.NewReader(payload)))
	if created.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", created.Code, created.Body.String())
	}
	var deployment Deployment
	if err := json.Unmarshal(created.Body.Bytes(), &deployment); err != nil {
		t.Fatal(err)
	}
	if deployment.ID != "dep-1" {
		t.Fatalf("expected dep-1, got %s", deployment.ID)
	}

	listed := httptest.NewRecorder()
	server.ServeHTTP(listed, httptest.NewRequest(http.MethodGet, "/v1/deployments", nil))
	if listed.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", listed.Code)
	}
}

func TestCreateDeploymentRejectsMissingFields(t *testing.T) {
	response := httptest.NewRecorder()
	NewServer().Handler().ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/v1/deployments", bytes.NewBufferString(`{"project":"demo"}`)))
	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", response.Code)
	}
}

func TestCreateDeploymentRejectsUnknownFields(t *testing.T) {
	response := httptest.NewRecorder()
	body := `{"project":"demo","function":"api","revision":"r1","target":"x","unexpected":true}`
	NewServer().Handler().ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/v1/deployments", bytes.NewBufferString(body)))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", response.Code)
	}
}

func TestClusterRegistrationRequiresConfiguredToken(t *testing.T) {
	response := httptest.NewRecorder()
	body := `{"id":"cluster-a","name":"Cluster A","region":"region-a","endpoint":"https://cluster-a.example","capabilities":["linux-x86_64"],"capacity":{"cpu_capacity_milli":4000,"cpu_available_milli":3000,"memory_capacity_bytes":8589934592,"memory_available_bytes":6442450944,"max_concurrent":100,"in_flight":0}}`
	NewServer().Handler().ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/v1/clusters/register", bytes.NewBufferString(body)))
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when cluster auth is not configured, got %d", response.Code)
	}
}

func TestRegisterClusterAndHeartbeat(t *testing.T) {
	now := time.Date(2026, 12, 22, 1, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	server := NewServerWithConfig(Config{ClusterAgentToken: "0123456789abcdef0123456789abcdef", HeartbeatTTL: 30 * time.Second, Now: clock}).Handler()
	registration := `{"id":"cluster-a","name":"Cluster A","region":"region-a","endpoint":"https://cluster-a.example","capabilities":["linux-x86_64","rust"],"capacity":{"cpu_capacity_milli":4000,"cpu_available_milli":3000,"memory_capacity_bytes":8589934592,"memory_available_bytes":6442450944,"max_concurrent":100,"in_flight":0}}`
	request := httptest.NewRequest(http.MethodPost, "/v1/clusters/register", bytes.NewBufferString(registration))
	request.Header.Set("Authorization", "Bearer 0123456789abcdef0123456789abcdef")
	created := httptest.NewRecorder()
	server.ServeHTTP(created, request)
	if created.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", created.Code, created.Body.String())
	}

	listed := httptest.NewRecorder()
	server.ServeHTTP(listed, httptest.NewRequest(http.MethodGet, "/v1/clusters", nil))
	if listed.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", listed.Code)
	}
	var list struct {
		Items []struct {
			Eligible bool `json:"eligible"`
		} `json:"items"`
	}
	if err := json.Unmarshal(listed.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Items) != 1 || !list.Items[0].Eligible {
		t.Fatalf("expected registered cluster to be eligible: %s", listed.Body.String())
	}

	now = now.Add(5 * time.Second)
	heartbeat := `{"state":"draining","capacity":{"cpu_capacity_milli":4000,"cpu_available_milli":2500,"memory_capacity_bytes":8589934592,"memory_available_bytes":5368709120,"max_concurrent":100,"in_flight":5}}`
	request = httptest.NewRequest(http.MethodPost, "/v1/clusters/cluster-a/heartbeat", bytes.NewBufferString(heartbeat))
	request.Header.Set("Authorization", "Bearer 0123456789abcdef0123456789abcdef")
	updated := httptest.NewRecorder()
	server.ServeHTTP(updated, request)
	if updated.Code != http.StatusOK {
		t.Fatalf("expected heartbeat 200, got %d: %s", updated.Code, updated.Body.String())
	}
	listed = httptest.NewRecorder()
	server.ServeHTTP(listed, httptest.NewRequest(http.MethodGet, "/v1/clusters", nil))
	if err := json.Unmarshal(listed.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Items) != 1 || list.Items[0].Eligible {
		t.Fatalf("draining cluster must not be eligible: %s", listed.Body.String())
	}
}

func TestScheduleSelectsHealthyCluster(t *testing.T) {
	now := time.Now().UTC()
	server := NewServerWithConfig(Config{ClusterAgentToken: "0123456789abcdef0123456789abcdef", HeartbeatTTL: time.Minute, Now: func() time.Time { return now }}).Handler()
	register := func(id string, cpuAvailable int) {
		t.Helper()
		payload := `{"id":"` + id + `","name":"` + id + `","region":"region-a","endpoint":"https://` + id + `.example","capabilities":["linux-x86_64","rust"],"capacity":{"cpu_capacity_milli":4000,"cpu_available_milli":` + itoa(uint64(cpuAvailable)) + `,"memory_capacity_bytes":8589934592,"memory_available_bytes":6442450944,"max_concurrent":100,"in_flight":0}}`
		request := httptest.NewRequest(http.MethodPost, "/v1/clusters/register", bytes.NewBufferString(payload))
		request.Header.Set("Authorization", "Bearer 0123456789abcdef0123456789abcdef")
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		if response.Code != http.StatusCreated {
			t.Fatalf("register %s: expected 201, got %d: %s", id, response.Code, response.Body.String())
		}
	}
	register("cluster-a", 1000)
	register("cluster-b", 3500)
	request := httptest.NewRequest(http.MethodPost, "/v1/schedule", bytes.NewBufferString(`{"region":"region-a","cpu_request_milli":500,"memory_request_bytes":1073741824,"required_capabilities":["rust"]}`))
	request.Header.Set("Authorization", "Bearer 0123456789abcdef0123456789abcdef")
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("expected schedule 200, got %d: %s", response.Code, response.Body.String())
	}
	var result struct {
		ClusterID          string `json:"cluster_id"`
		ReservationCreated bool   `json:"reservation_created"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.ClusterID != "cluster-b" {
		t.Fatalf("expected cluster-b, got %s", result.ClusterID)
	}
	if result.ReservationCreated {
		t.Fatal("v0.2 selector must not claim to reserve resources")
	}
}

func TestScheduleReturnsUnavailableWithoutCapacity(t *testing.T) {
	server := NewServerWithConfig(Config{ClusterAgentToken: "0123456789abcdef0123456789abcdef"}).Handler()
	request := httptest.NewRequest(http.MethodPost, "/v1/schedule", bytes.NewBufferString(`{"cpu_request_milli":100,"memory_request_bytes":1024}`))
	request.Header.Set("Authorization", "Bearer 0123456789abcdef0123456789abcdef")
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d: %s", response.Code, response.Body.String())
	}
}

func TestInternalRoutesRejectInvalidBearerToken(t *testing.T) {
	server := NewServerWithConfig(Config{ClusterAgentToken: "0123456789abcdef0123456789abcdef"}).Handler()
	request := httptest.NewRequest(http.MethodPost, "/v1/schedule", bytes.NewBufferString(`{"cpu_request_milli":100,"memory_request_bytes":1024}`))
	request.Header.Set("Authorization", "Bearer wrong-secret")
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", response.Code)
	}
}
