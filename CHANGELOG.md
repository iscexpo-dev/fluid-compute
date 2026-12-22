# Changelog

## [0.2.0] - 2026-12-22

### Added

- In-memory cluster registry with duplicate protection, validated capacity, heartbeat updates, and deterministic inventory ordering.
- Cluster heartbeat freshness evaluation and `ready` / `draining` states.
- Health- and capability-aware placement selector with region, CPU, memory, and concurrency eligibility checks.
- Deterministic normalized free-capacity scoring and stable cluster-ID tie-breaking.
- Authenticated cluster registration, heartbeat, and scheduling HTTP endpoints.
- Go cluster-agent process with registration, periodic heartbeat, graceful shutdown, and retry-on-registration-conflict behavior.
- Cluster-agent environment configuration example and operational documentation.
- Tests for registry behavior, agent HTTP behavior, authorization, API contracts, and scheduling decisions.

### Changed

- Control-plane service version is now `0.2.0`.
- Roadmap and architecture docs now distinguish implemented v0.2 behavior from Kubernetes execution and production features still planned.

### Limitations

- Registry and deployment state remain in memory.
- Agent capacity is statically configured and is not discovered from Kubernetes.
- The scheduler returns a recommendation only; it does not reserve capacity or dispatch invocations.
- Shared bearer authentication is for trusted development environments only; production mTLS and per-cluster identities are not yet implemented.
