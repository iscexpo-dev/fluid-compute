package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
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
