# ADR 0004: Cluster registry and placement selector

- Status: Accepted for v0.2 prototype
- Date: 2026-12-22

## Context

Fluid needs to discover independent compute clusters, determine whether their capacity reports are fresh, and choose a viable destination for a workload. The first iteration must be testable without provisioning Kubernetes clusters or depending on a cloud provider.

## Decision

1. Define a provider-neutral cluster model in `control-plane/internal/cluster`.
2. Implement an in-memory registry behind a `Registry` interface.
3. Require a shared bearer secret of at least 32 characters for cluster registration, heartbeat, and scheduling routes in the v0.2 prototype.
4. Mark a cluster eligible only when it is `ready`, has a fresh heartbeat, advertises every required capability, and reports enough CPU, memory, and concurrency capacity.
5. Score eligible clusters by normalized remaining CPU, memory, and concurrency headroom; use stable cluster-ID ordering for score ties.
6. Return a placement recommendation only. Do not claim to reserve capacity or dispatch invocations in v0.2.
7. Keep cluster endpoints bound to trusted networks. Replace the bootstrap bearer secret with per-cluster identity, mTLS, rotation, and RBAC before production exposure.

## Consequences

- The registry and selector can be tested independently of Kubernetes.
- Two local cluster-agent processes can exercise registration, heartbeat, stale detection, draining, and placement behavior.
- The in-memory registry loses state on restart and is not suitable for multiple control-plane replicas.
- Capacity values are operator-configured snapshots, not measured live from Kubernetes nodes.
- Concurrent scheduling calls can select the same apparent free capacity because leases/reservations are deferred.
- The next implementation slice must add a Kubernetes provider/agent, durable storage, capacity reservations, and actual dispatch.

## Alternatives considered

- Direct Kubernetes API calls inside HTTP handlers: rejected because it couples API handlers to a specific cluster provider and makes testing harder.
- Weighted round-robin: rejected because it ignores hard requirements and resource availability.
- Atomic resource reservations in v0.2: deferred to keep the first slice focused on registry and placement policy; the API explicitly exposes `reservation_created: false` so callers cannot mistake a recommendation for admission.
