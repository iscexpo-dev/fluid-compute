# Fluid Compute Roadmap

## v0.1 — Foundation

- [x] Establish control-plane/data-plane architecture boundaries.
- [x] Create Rust workspace and native CLI starter.
- [x] Add host target detection and supported target registry.
- [x] Add Cargo build orchestration for host/explicit targets.
- [x] Add Rust runtime request/response primitives.
- [x] Add versioned router/worker frame model.
- [x] Add Go control-plane health/version/cluster/deployment starter API.
- [x] Add cross-platform Rust CI matrix and Go tests.
- [ ] Validate full native CI on macOS, Linux, and Windows.
- [ ] Add persistent database-backed deployment state.
- [ ] Add control-plane authentication and authorization.
- [ ] Add OCI artifact packaging and registry publishing.
- [ ] Connect deployment records to a real reconciler.

## v0.2 — First executable cluster

- [ ] Provision two independent Kubernetes clusters in one region.
- [ ] Add cluster agent registration, mTLS, heartbeat, and capability reporting.
- [ ] Deploy workloads using Kubernetes/Knative adapters.
- [ ] Add immutable deployment revisions and readiness checks.
- [ ] Add a regional router and function dispatcher.
- [ ] Route invocations to healthy clusters and instances.
- [ ] Add bounded admission control and hard concurrency limits.
- [ ] Add warm instance reuse and graceful drain.

## v0.3 — Fluid execution

- [ ] Implement concurrency-aware instance selection.
- [ ] Add demand-driven autoscaling and scale-to-zero.
- [ ] Add Rust runtime supervisor and worker protocol transport.
- [ ] Implement incremental streaming and backpressure.
- [ ] Add cancellation and per-invocation deadlines.
- [ ] Add tenant/process/network isolation tests.

## v0.4 — Event-driven compute

- [ ] Add durable queue adapter.
- [ ] Add webhook signature verification and deduplication.
- [ ] Add at-least-once retry and dead-letter semantics.
- [ ] Add background jobs and scheduled invocations.
- [ ] Add queue-depth autoscaling.

## v0.5 — Production hardening

- [ ] Add PostgreSQL-backed control-plane state and reconciliation.
- [ ] Add quotas, metering, and usage export.
- [ ] Add artifact signing, provenance, and SBOM.
- [ ] Add multi-zone and multi-region placement/failover.
- [ ] Add canary deployment and automatic rollback.
- [ ] Add SLO dashboards, load tests, chaos tests, and disaster recovery.
