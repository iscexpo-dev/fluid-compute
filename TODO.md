# Fluid Compute v0.1 TODO

## P0 — Repository foundation

- [x] Add root architecture and mandatory agent instructions.
- [x] Establish Go control-plane / Rust toolchain split.
- [x] Create Rust workspace and cross-platform CLI.
- [x] Add target-triple discovery and validation.
- [x] Add Cargo build driver.
- [x] Add Rust runtime SDK primitives and protocol frame models.
- [x] Add Go HTTP API prototype and tests.
- [x] Add CI for Rust on Ubuntu, macOS, Windows.
- [ ] Run CI on GitHub Actions after repository import.
- [ ] Add release workflow for native CLI artifacts.

## P0 — Next implementation slice

- [ ] Add PostgreSQL repository interface and migrations.
- [ ] Add authentication middleware and project-scoped authorization.
- [ ] Replace in-memory deployment store with persistent storage.
- [ ] Add deployment manifest schema and validation.
- [ ] Add artifact metadata schema and digest validation.
- [ ] Add OCI image builder and registry adapter.
- [ ] Add a reconciler that turns desired deployment state into cluster workloads.

## P1 — First two-cluster runtime

- [ ] Add Kubernetes provider interface and adapter.
- [ ] Add cluster agent, heartbeat, mTLS, and capability reporting.
- [ ] Add two-cluster test environment.
- [ ] Add regional router and health-aware cluster selection.
- [ ] Add function dispatcher and worker registration.
- [ ] Add bounded queues, request deadlines, and overload responses.
- [ ] Add warm instance pool and concurrency accounting.
- [ ] Add cluster draining and failure redistribution.

## P1 — Rust function runtime

- [ ] Define stable request/response runtime ABI independent of compiler internals.
- [ ] Add async handler adapter and Tokio runtime integration.
- [ ] Add streaming response body abstraction.
- [ ] Add request-context isolation and cancellation tests.
- [ ] Add runtime supervisor and health/readiness protocol.
- [ ] Add Linux x86_64 worker image.

## P2 — Advanced compute

- [ ] Add remote native build workers for target-specific builds.
- [ ] Add content-addressed remote build cache.
- [ ] Add build provenance, signing, SBOM, and vulnerability checks.
- [ ] Add durable webhooks and background jobs.
- [ ] Add agent execution tracing and durable checkpoints.
- [ ] Add multi-region traffic management and failover.
- [ ] Add metering, quotas, and cost optimization.
