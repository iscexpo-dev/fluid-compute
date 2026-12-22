# Fluid Compute Roadmap

## v0.1 — Foundation

- [x] Establish control-plane/data-plane architecture boundaries.
- [x] Create Rust workspace and native CLI starter.
- [x] Add host target detection and supported target registry.
- [x] Add Cargo build orchestration for host/explicit targets.
- [x] Add Rust runtime SDK primitives and versioned protocol frame model.
- [x] Add Go control-plane health/version/deployment starter API.
- [x] Add cross-platform Rust CI matrix and Go tests.

## v0.2 — Cluster registry and placement prototype

- [x] Add provider-neutral cluster model and in-memory registry.
- [x] Add authenticated cluster registration and heartbeat endpoints.
- [x] Add cluster-agent binary and periodic heartbeat reporting.
- [x] Add heartbeat freshness and `ready` / `draining` state.
- [x] Add health/capability/resource-aware placement selection.
- [x] Add deterministic capacity scoring and no-capacity response.
- [x] Add API schemas, operational docs, and unit/contract tests.
- [ ] Run native Rust CI on macOS, Linux, and Windows after import.
- [ ] Validate cross-platform Go builds for the cluster agent.
- [ ] Test two agents using distinct local endpoints in a manual demo.

**v0.2 is a placement prototype, not a functioning cluster execution plane.** Capacity snapshots are configured, registry state is in-memory, and selection does not reserve resources.

## v0.3 — Real cluster integration and admission

- [ ] Add Kubernetes provider abstraction and adapter.
- [ ] Integrate Knative Serving for function lifecycle.
- [ ] Add cluster discovery and measured capacity reporting.
- [ ] Add PostgreSQL registry/repository and migrations.
- [ ] Add mTLS or workload identity, credential rotation, and RBAC.
- [ ] Add atomic capacity leases/reservations and recovery of expired leases.
- [ ] Reconcile immutable deployment revisions to cluster workloads.
- [ ] Add two-cluster integration tests and controlled draining.

## v0.4 — Fluid execution

- [ ] Add regional router, dispatcher, and runtime worker registration.
- [ ] Implement concurrency-aware instance selection and warm reuse.
- [ ] Add demand-driven autoscaling and scale-to-zero.
- [ ] Add Rust runtime supervisor and worker protocol transport.
- [ ] Implement incremental streaming and backpressure.
- [ ] Add cancellation, deadlines, and tenant/process/network isolation tests.

## v0.5 — Event-driven compute

- [ ] Add durable queue adapter.
- [ ] Add webhook signature verification and deduplication.
- [ ] Add at-least-once retry and dead-letter semantics.
- [ ] Add background jobs and scheduled invocations.
- [ ] Add queue-depth autoscaling.

## v0.6 — Production hardening

- [ ] Add quotas, metering, and usage export.
- [ ] Add artifact signing, provenance, and SBOM.
- [ ] Add multi-zone and multi-region placement/failover.
- [ ] Add canary deployment and automatic rollback.
- [ ] Add SLO dashboards, load tests, chaos tests, and disaster recovery.
