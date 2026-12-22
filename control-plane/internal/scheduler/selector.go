package scheduler

import (
	"errors"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/iscexpo-dev/fluid-compute/control-plane/internal/cluster"
)

var ErrNoCapacity = errors.New("no eligible cluster has sufficient capacity")

type Requirements struct {
	Region               string   `json:"region,omitempty"`
	CPURequestMilli      int64    `json:"cpu_request_milli"`
	MemoryRequestBytes   uint64   `json:"memory_request_bytes"`
	RequiredCapabilities []string `json:"required_capabilities,omitempty"`
}

type Decision struct {
	Cluster cluster.Cluster `json:"cluster"`
	Score   float64         `json:"score"`
}

// Select chooses the eligible cluster with the greatest normalized free-capacity score.
// It is a placement recommendation only; it does not reserve resources or dispatch work.
func Select(candidates []cluster.Cluster, requirements Requirements, now time.Time, heartbeatTTL time.Duration) (Decision, error) {
	if requirements.CPURequestMilli < 0 || requirements.MemoryRequestBytes == 0 {
		return Decision{}, errors.New("CPU request must not be negative and memory request must be positive")
	}

	eligible := make([]cluster.Cluster, 0, len(candidates))
	for _, item := range candidates {
		if !isEligible(item, requirements, now, heartbeatTTL) {
			continue
		}
		eligible = append(eligible, item)
	}
	if len(eligible) == 0 {
		return Decision{}, ErrNoCapacity
	}

	sort.Slice(eligible, func(i, j int) bool {
		scoreI := score(eligible[i], requirements)
		scoreJ := score(eligible[j], requirements)
		if math.Abs(scoreI-scoreJ) < 1e-12 {
			return eligible[i].ID < eligible[j].ID
		}
		return scoreI > scoreJ
	})
	chosen := eligible[0]
	return Decision{Cluster: chosen, Score: score(chosen, requirements)}, nil
}

func isEligible(item cluster.Cluster, requirements Requirements, now time.Time, heartbeatTTL time.Duration) bool {
	if item.State != cluster.StateReady || !cluster.IsFresh(item, now, heartbeatTTL) || cluster.ValidateCapacity(item.Capacity) != nil {
		return false
	}
	if requirements.Region != "" && !strings.EqualFold(strings.TrimSpace(item.Region), strings.TrimSpace(requirements.Region)) {
		return false
	}
	capacity := item.Capacity
	if capacity.CPUAvailableMilli < requirements.CPURequestMilli || capacity.MemoryAvailableBytes < requirements.MemoryRequestBytes || capacity.InFlight >= capacity.MaxConcurrent {
		return false
	}
	capabilities := make(map[string]struct{}, len(item.Capabilities))
	for _, value := range item.Capabilities {
		capabilities[strings.ToLower(strings.TrimSpace(value))] = struct{}{}
	}
	for _, required := range requirements.RequiredCapabilities {
		if _, ok := capabilities[strings.ToLower(strings.TrimSpace(required))]; !ok {
			return false
		}
	}
	return true
}

func score(item cluster.Cluster, requirements Requirements) float64 {
	capacity := item.Capacity
	cpuFree := float64(capacity.CPUAvailableMilli-requirements.CPURequestMilli) / float64(capacity.CPUCapacityMilli)
	memoryFree := float64(capacity.MemoryAvailableBytes-requirements.MemoryRequestBytes) / float64(capacity.MemoryCapacityBytes)
	concurrencyFree := float64(capacity.MaxConcurrent-capacity.InFlight) / float64(capacity.MaxConcurrent)
	return 0.4*cpuFree + 0.4*memoryFree + 0.2*concurrencyFree
}
