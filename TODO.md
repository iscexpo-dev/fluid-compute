# Fluid Compute v0.2 TODO

## Completed in v0.1 foundation

- [x] Establish Go control-plane / Rust toolchain split.
- [x] Create Rust workspace, native CLI, target registry, and Cargo build driver.
- [x] Add Rust function SDK primitives and versioned invocation frame models.
- [x] Add Go HTTP API starter and cross-platform Rust CI.

## Completed in v0.2 prototype

- [x] Add provider-neutral cluster model and registry interface.
- [x] Add in-memory registration store with duplicate protection and validation.
- [x] Add capacity model for CPU, memory, and concurrency.
- [x] Add authenticated cluster registration and heartbeat endpoints.
- [x] Add heartbeat TTL evaluation and `ready` / `draining` state.
- [x] Add cluster-agent executable with periodic heartbeat reporting.
- [x] Add capacity-aware selector for region, capabilities, CPU, memory, and concurrency.
- [x] Add deterministic tie-breaking and no-capacity response.
- [x] Add OpenAPI schemas, ADR, operations documentation, and tests.

## P0 — v0.3 execution prerequisites

- [ ] Replace the shared bootstrap bearer secret with scoped cluster identity and mTLS/workload identity.
- [ ] Add persistent PostgreSQL registry and deployment repositories with migrations.
- [ ] Add Kubernetes provider interface and read-only cluster discovery adapter.
- [ ] Replace static agent capacity settings with measured cluster/node/pod metrics.
- [ ] Add heartbeat jitter, exponential retry/backoff, and registration lease expiration.
- [ ] Add atomic capacity lease/reservation with TTL, idempotency, and release.
- [ ] Add deployment revision reconciliation and readiness state.
- [ ] Add immutable artifact metadata and digest verification.

## P1 — First real execution path

- [ ] Add Kubernetes/Knative deployment adapter.
- [ ] Add regional router and function dispatcher.
- [ ] Add worker registration and runtime supervisor.
- [ ] Route invocations only after capacity is reserved.
- [ ] Add bounded admission queues, deadlines, and overload responses.
- [ ] Add cluster draining with in-flight accounting.
- [ ] Add two-cluster integration environment and failover tests.

## P1 — Rust function runtime

- [ ] Define stable request/response runtime ABI independent of compiler internals.
- [ ] Add async handler adapter and Tokio runtime integration.
- [ ] Add streaming response body abstraction and backpressure.
- [ ] Add request-context isolation and cancellation tests.
- [ ] Add Linux worker image and readiness protocol.

## P2 — Advanced compute

- [ ] Add concurrency-aware warm instance pools and autoscaling.
- [ ] Add durable webhooks and background jobs.
- [ ] Add remote native build workers and content-addressed build cache.
- [ ] Add build provenance, signing, SBOM, and vulnerability checks.
- [ ] Add multi-region placement/failover, metering, quotas, and cost optimization.
