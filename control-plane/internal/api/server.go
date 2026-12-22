package api

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/iscexpo-dev/fluid-compute/control-plane/internal/cluster"
	"github.com/iscexpo-dev/fluid-compute/control-plane/internal/scheduler"
)

const Version = "0.2.0"
const maxBodyBytes = 1 << 20

type Deployment struct {
	ID        string    `json:"id"`
	Project   string    `json:"project"`
	Function  string    `json:"function"`
	Revision  string    `json:"revision"`
	Target    string    `json:"target"`
	CreatedAt time.Time `json:"created_at"`
}

type createDeploymentRequest struct {
	Project  string `json:"project"`
	Function string `json:"function"`
	Revision string `json:"revision"`
	Target   string `json:"target"`
}

type deploymentStore struct {
	mu   sync.RWMutex
	data []Deployment
	next uint64
}

func (s *deploymentStore) create(input createDeploymentRequest) Deployment {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next++
	item := Deployment{
		ID:        "dep-" + itoa(s.next),
		Project:   input.Project,
		Function:  input.Function,
		Revision:  input.Revision,
		Target:    input.Target,
		CreatedAt: time.Now().UTC(),
	}
	s.data = append(s.data, item)
	return item
}

func (s *deploymentStore) list() []Deployment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Deployment, len(s.data))
	copy(result, s.data)
	return result
}

type Config struct {
	ClusterAgentToken string
	HeartbeatTTL      time.Duration
	Now               func() time.Time
	ClusterRegistry   cluster.Registry
}

type Server struct {
	deployments       *deploymentStore
	clusters          cluster.Registry
	clusterAgentToken string
	heartbeatTTL      time.Duration
	now               func() time.Time
}

type clusterView struct {
	cluster.Cluster
	HeartbeatFresh bool `json:"heartbeat_fresh"`
	Eligible       bool `json:"eligible"`
}

type scheduleRequest struct {
	Region               string   `json:"region,omitempty"`
	CPURequestMilli      int64    `json:"cpu_request_milli"`
	MemoryRequestBytes   uint64   `json:"memory_request_bytes"`
	RequiredCapabilities []string `json:"required_capabilities,omitempty"`
}

type scheduleResponse struct {
	ClusterID          string  `json:"cluster_id"`
	Endpoint           string  `json:"endpoint"`
	Region             string  `json:"region"`
	Score              float64 `json:"score"`
	ReservationCreated bool    `json:"reservation_created"`
}

func NewServer() *Server {
	return NewServerWithConfig(Config{})
}

func NewServerWithConfig(config Config) *Server {
	if config.ClusterRegistry == nil {
		config.ClusterRegistry = cluster.NewMemoryRegistry()
	}
	if config.HeartbeatTTL <= 0 {
		config.HeartbeatTTL = 45 * time.Second
	}
	if config.Now == nil {
		config.Now = time.Now
	}
	return &Server{
		deployments:       &deploymentStore{data: make([]Deployment, 0)},
		clusters:          config.ClusterRegistry,
		clusterAgentToken: config.ClusterAgentToken,
		heartbeatTTL:      config.HeartbeatTTL,
		now:               config.Now,
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /readyz", s.ready)
	mux.HandleFunc("GET /v1/version", s.version)
	mux.HandleFunc("GET /v1/clusters", s.listClusters)
	mux.HandleFunc("POST /v1/clusters/register", s.registerCluster)
	mux.HandleFunc("POST /v1/clusters/{clusterID}/heartbeat", s.heartbeatCluster)
	mux.HandleFunc("POST /v1/schedule", s.schedule)
	mux.HandleFunc("GET /v1/deployments", s.listDeployments)
	mux.HandleFunc("POST /v1/deployments", s.createDeployment)
	return requestID(mux)
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) ready(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) version(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"service": "fluid-control-plane", "version": Version})
}

func (s *Server) listClusters(w http.ResponseWriter, _ *http.Request) {
	now := s.now().UTC()
	items := s.clusters.List()
	views := make([]clusterView, 0, len(items))
	for _, item := range items {
		fresh := cluster.IsFresh(item, now, s.heartbeatTTL)
		views = append(views, clusterView{
			Cluster:        item,
			HeartbeatFresh: fresh,
			Eligible:       fresh && item.State == cluster.StateReady,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": views, "count": len(views), "heartbeat_ttl_seconds": int64(s.heartbeatTTL.Seconds())})
}

func (s *Server) registerCluster(w http.ResponseWriter, r *http.Request) {
	if !s.authorizeInternal(w, r) {
		return
	}
	var input cluster.Registration
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must contain exactly one valid cluster registration object")
		return
	}
	item, err := s.clusters.Register(input, s.now().UTC())
	if err != nil {
		if errors.Is(err, cluster.ErrAlreadyExists) {
			writeError(w, http.StatusConflict, "cluster_exists", "cluster id is already registered")
			return
		}
		writeError(w, http.StatusUnprocessableEntity, "invalid_cluster", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) heartbeatCluster(w http.ResponseWriter, r *http.Request) {
	if !s.authorizeInternal(w, r) {
		return
	}
	var input cluster.Heartbeat
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must contain exactly one valid heartbeat object")
		return
	}
	item, err := s.clusters.Heartbeat(r.PathValue("clusterID"), input, s.now().UTC())
	if err != nil {
		if errors.Is(err, cluster.ErrNotFound) {
			writeError(w, http.StatusNotFound, "cluster_not_found", "cluster is not registered")
			return
		}
		writeError(w, http.StatusUnprocessableEntity, "invalid_heartbeat", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) schedule(w http.ResponseWriter, r *http.Request) {
	if !s.authorizeInternal(w, r) {
		return
	}
	var input scheduleRequest
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must contain exactly one valid scheduling request")
		return
	}
	decision, err := scheduler.Select(s.clusters.List(), scheduler.Requirements{
		Region:               input.Region,
		CPURequestMilli:      input.CPURequestMilli,
		MemoryRequestBytes:   input.MemoryRequestBytes,
		RequiredCapabilities: input.RequiredCapabilities,
	}, s.now().UTC(), s.heartbeatTTL)
	if err != nil {
		if errors.Is(err, scheduler.ErrNoCapacity) {
			writeError(w, http.StatusServiceUnavailable, "no_capacity", "no healthy cluster satisfies the requested region, capabilities, and resources")
			return
		}
		writeError(w, http.StatusUnprocessableEntity, "invalid_requirements", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, scheduleResponse{
		ClusterID:          decision.Cluster.ID,
		Endpoint:           decision.Cluster.Endpoint,
		Region:             decision.Cluster.Region,
		Score:              decision.Score,
		ReservationCreated: false,
	})
}

func (s *Server) authorizeInternal(w http.ResponseWriter, r *http.Request) bool {
	if len(s.clusterAgentToken) < 32 {
		writeError(w, http.StatusServiceUnavailable, "internal_auth_not_configured", "configure FLUID_CLUSTER_TOKEN with at least 32 characters before enabling cluster-agent and scheduler endpoints")
		return false
	}
	provided := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	if len(provided) != len(s.clusterAgentToken) || subtle.ConstantTimeCompare([]byte(provided), []byte(s.clusterAgentToken)) != 1 {
		writeError(w, http.StatusUnauthorized, "unauthorized", "a valid cluster-agent bearer token is required")
		return false
	}
	return true
}

func (s *Server) listDeployments(w http.ResponseWriter, _ *http.Request) {
	items := s.deployments.list()
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) createDeployment(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var input createDeploymentRequest
	if err := decoder.Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must be a valid deployment object")
		return
	}
	if err := ensureEOF(decoder); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must contain exactly one JSON object")
		return
	}
	if strings.TrimSpace(input.Project) == "" || strings.TrimSpace(input.Function) == "" || strings.TrimSpace(input.Revision) == "" || strings.TrimSpace(input.Target) == "" {
		writeError(w, http.StatusUnprocessableEntity, "missing_field", "project, function, revision, and target are required")
		return
	}
	item := s.deployments.create(input)
	writeJSON(w, http.StatusCreated, item)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, output any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(output); err != nil {
		return err
	}
	return ensureEOF(decoder)
}

func ensureEOF(decoder *json.Decoder) error {
	var extra any
	err := decoder.Decode(&extra)
	if errors.Is(err, io.EOF) {
		return nil
	}
	return errors.New("unexpected trailing JSON")
}

type errorResponse struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	var response errorResponse
	response.Error.Code = code
	response.Error.Message = message
	writeJSON(w, status, response)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Request-ID") == "" {
			w.Header().Set("X-Request-ID", "fluid-local")
		} else {
			w.Header().Set("X-Request-ID", r.Header.Get("X-Request-ID"))
		}
		next.ServeHTTP(w, r)
	})
}

func itoa(value uint64) string {
	if value == 0 {
		return "0"
	}
	var buf [20]byte
	index := len(buf)
	for value > 0 {
		index--
		buf[index] = byte('0' + value%10)
		value /= 10
	}
	return string(buf[index:])
}
