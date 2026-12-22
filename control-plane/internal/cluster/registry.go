package cluster

import (
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"
)

var (
	ErrAlreadyExists = errors.New("cluster already exists")
	ErrNotFound      = errors.New("cluster not found")
)

type State string

const (
	StateReady    State = "ready"
	StateDraining State = "draining"
)

type Capacity struct {
	CPUCapacityMilli     int64  `json:"cpu_capacity_milli"`
	CPUAvailableMilli    int64  `json:"cpu_available_milli"`
	MemoryCapacityBytes  uint64 `json:"memory_capacity_bytes"`
	MemoryAvailableBytes uint64 `json:"memory_available_bytes"`
	MaxConcurrent        uint32 `json:"max_concurrent"`
	InFlight             uint32 `json:"in_flight"`
}

type Registration struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Region       string   `json:"region"`
	Endpoint     string   `json:"endpoint"`
	Capabilities []string `json:"capabilities"`
	Capacity     Capacity `json:"capacity"`
}

type Heartbeat struct {
	State    State    `json:"state"`
	Capacity Capacity `json:"capacity"`
}

type Cluster struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Region        string    `json:"region"`
	Endpoint      string    `json:"endpoint"`
	Capabilities  []string  `json:"capabilities"`
	State         State     `json:"state"`
	Capacity      Capacity  `json:"capacity"`
	RegisteredAt  time.Time `json:"registered_at"`
	LastHeartbeat time.Time `json:"last_heartbeat"`
}

type Registry interface {
	Register(input Registration, now time.Time) (Cluster, error)
	Heartbeat(id string, input Heartbeat, now time.Time) (Cluster, error)
	List() []Cluster
}

type MemoryRegistry struct {
	mu       sync.RWMutex
	clusters map[string]Cluster
}

func NewMemoryRegistry() *MemoryRegistry {
	return &MemoryRegistry{clusters: make(map[string]Cluster)}
}

func (r *MemoryRegistry) Register(input Registration, now time.Time) (Cluster, error) {
	if err := ValidateRegistration(input); err != nil {
		return Cluster{}, err
	}
	if now.IsZero() {
		return Cluster{}, errors.New("registration timestamp must be set")
	}

	item := Cluster{
		ID:            strings.TrimSpace(input.ID),
		Name:          strings.TrimSpace(input.Name),
		Region:        strings.TrimSpace(input.Region),
		Endpoint:      strings.TrimSpace(input.Endpoint),
		Capabilities:  normalizeCapabilities(input.Capabilities),
		State:         StateReady,
		Capacity:      input.Capacity,
		RegisteredAt:  now.UTC(),
		LastHeartbeat: now.UTC(),
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.clusters[item.ID]; exists {
		return Cluster{}, ErrAlreadyExists
	}
	r.clusters[item.ID] = item
	return clone(item), nil
}

func (r *MemoryRegistry) Heartbeat(id string, input Heartbeat, now time.Time) (Cluster, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return Cluster{}, errors.New("cluster id is required")
	}
	if err := ValidateCapacity(input.Capacity); err != nil {
		return Cluster{}, err
	}
	if input.State != StateReady && input.State != StateDraining {
		return Cluster{}, fmt.Errorf("state must be %q or %q", StateReady, StateDraining)
	}
	if now.IsZero() {
		return Cluster{}, errors.New("heartbeat timestamp must be set")
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	item, exists := r.clusters[id]
	if !exists {
		return Cluster{}, ErrNotFound
	}
	item.State = input.State
	item.Capacity = input.Capacity
	item.LastHeartbeat = now.UTC()
	r.clusters[id] = item
	return clone(item), nil
}

func (r *MemoryRegistry) List() []Cluster {
	r.mu.RLock()
	defer r.mu.RUnlock()
	items := make([]Cluster, 0, len(r.clusters))
	for _, item := range r.clusters {
		items = append(items, clone(item))
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	return items
}

func ValidateRegistration(input Registration) error {
	id := strings.TrimSpace(input.ID)
	if id == "" || len(id) > 63 {
		return errors.New("id must contain between 1 and 63 characters")
	}
	for index, char := range id {
		valid := char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9' || index > 0 && (char == '-' || char == '_' || char == '.')
		if !valid {
			return errors.New("id may contain only letters, digits, dots, underscores, and hyphens")
		}
	}
	if strings.TrimSpace(input.Name) == "" {
		return errors.New("name is required")
	}
	if strings.TrimSpace(input.Region) == "" {
		return errors.New("region is required")
	}
	parsed, err := url.Parse(strings.TrimSpace(input.Endpoint))
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return errors.New("endpoint must be an absolute HTTP or HTTPS URL")
	}
	if len(normalizeCapabilities(input.Capabilities)) == 0 {
		return errors.New("at least one capability is required")
	}
	return ValidateCapacity(input.Capacity)
}

func ValidateCapacity(value Capacity) error {
	if value.CPUCapacityMilli <= 0 || value.CPUAvailableMilli < 0 || value.CPUAvailableMilli > value.CPUCapacityMilli {
		return errors.New("CPU capacity must be positive and available CPU must be within capacity")
	}
	if value.MemoryCapacityBytes == 0 || value.MemoryAvailableBytes > value.MemoryCapacityBytes {
		return errors.New("memory capacity must be positive and available memory must be within capacity")
	}
	if value.MaxConcurrent == 0 || value.InFlight > value.MaxConcurrent {
		return errors.New("max_concurrent must be positive and in_flight must not exceed it")
	}
	return nil
}

func IsFresh(item Cluster, now time.Time, ttl time.Duration) bool {
	if ttl <= 0 || item.LastHeartbeat.IsZero() {
		return false
	}
	age := now.Sub(item.LastHeartbeat)
	return age >= 0 && age <= ttl
}

func normalizeCapabilities(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.ToLower(strings.TrimSpace(value))
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}

func clone(item Cluster) Cluster {
	item.Capabilities = append([]string(nil), item.Capabilities...)
	return item
}
