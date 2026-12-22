# Fluid Compute

**Fluid Compute v0.2.0** is an experimental, multi-cluster serverless compute platform foundation. It combines a Go control plane with a Rust-native developer toolchain and function SDK, and introduces cluster registration, heartbeat reporting, and capacity-aware placement recommendations.

> **Status:** development prototype, not production serverless infrastructure. The v0.2 cluster registry and deployment metadata are in-memory. Cluster agents report configured capacity values (not live Kubernetes metrics). The scheduler returns an advisory placement decision; it does not reserve resources, dispatch invocations, or start containers. Kubernetes/Knative integration, durable state, real request routing, and the execution data plane remain future work.

## v0.2 highlights

- Native Rust developer CLI and compiler orchestration for macOS, Linux, and Windows.
- Rust function SDK primitives and versioned invocation protocol models.
- Go control-plane API with cluster registration and heartbeat endpoints.
- Cluster-agent process for periodic registration/heartbeat reporting.
- Freshness-aware `ready` / `draining` cluster eligibility.
- Capacity-aware, deterministic placement selection using region, capabilities, CPU, memory, and concurrency headroom.
- Bearer authentication for internal cluster-agent and scheduler endpoints (minimum 32-character token).
- OpenAPI contract, architecture decision record, and Go unit/contract tests.

## Architecture

```text
Developer workstation (macOS / Linux / Windows)
  fluid CLI (Rust)
    └── host detection / Cargo build / target validation
             │
             ▼
       Immutable build artifact (packaging integration planned)
             │
             ▼
Go control plane ─── in-memory deployment metadata
       │
       ├── Cluster registry ◄── fluid-cluster-agent (Go)
       │       └── registration / heartbeat / capacity snapshot
       │
       └── Placement selector
               └── eligible cluster recommendation

Future data plane: edge/router → dispatcher → reserved capacity → Rust worker
```

The control plane manages configuration and placement metadata. The future data plane will route and execute invocations regionally; requests should not synchronously depend on a global control-plane scheduler for every invocation.

## Repository layout

```text
control-plane/
  cmd/
    fluid-control-plane/    Control-plane HTTP service
    fluid-cluster-agent/    Cluster registration and heartbeat agent
  internal/
    agent/                  Agent HTTP client and heartbeat loop
    api/                    Versioned HTTP handlers
    cluster/                Registry model, validation, in-memory store
    scheduler/              Health/capacity-aware placement selector
rust/
  crates/
    fluid-cli/              Native cross-platform developer CLI
    fluid-targets/          Host and target-triple registry
    fluid-compiler/         Cargo build orchestration
    fluid-protocol/         Versioned router/worker frame types
    fluid-runtime/          Rust function SDK primitives
examples/                   Example Rust HTTP function
api/openapi/                HTTP API contract
architecture/adr/           Architecture decision records
.github/workflows/          Cross-platform CI and release workflows
```

## Prerequisites

- Rust stable toolchain with `rustfmt` and `clippy` (`rustup`, `cargo`, `rustc`).
- Go 1.23 or newer.
- A platform linker and SDK for the target being compiled. Cross-target compilation may require additional system toolchains beyond `rustup target add`.

## Quick start

### Check and test the Rust workspace

```bash
cd rust
cargo fmt --all -- --check
cargo test --workspace
cargo clippy --workspace --all-targets -- -D warnings
cargo run -p fluid-cli -- rust doctor
cargo run -p fluid-cli -- rust targets
```

### Build the example Rust function

```bash
cd rust
cargo run -p fluid-cli -- build \
  --manifest-path ../examples/rust-http-function/Cargo.toml \
  --target host \
  --profile release
```

Cross-compilation requires the matching target component plus a compatible linker, C toolchain, SDK, and system libraries. Installing a Rust target alone is not sufficient.

### Run the control plane and two local agents

See [`control-plane/README.md`](control-plane/README.md) for complete commands. In brief:

```bash
cd control-plane
export FLUID_CLUSTER_TOKEN="$(openssl rand -hex 32)"
export FLUID_LISTEN_ADDR="127.0.0.1:8080"
go run ./cmd/fluid-control-plane
```

In separate terminals, run `go run ./cmd/fluid-cluster-agent` with different cluster IDs, endpoints, and configured capacity. Two agent processes exercise multi-cluster registry and selection behavior without requiring Kubernetes.

### Inspect clusters and request a placement recommendation

```bash
curl http://127.0.0.1:8080/v1/clusters

curl -X POST http://127.0.0.1:8080/v1/schedule \
  -H "Authorization: Bearer $FLUID_CLUSTER_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"region":"local","cpu_request_milli":500,"memory_request_bytes":536870912,"required_capabilities":["linux-x86_64","rust"]}'
```

The schedule response includes `reservation_created: false`. It is a placement recommendation, not a concurrency-safe admission guarantee.

## API endpoints

| Method | Path | Purpose |
|---|---|---|
| GET | `/healthz` | Liveness |
| GET | `/readyz` | Readiness |
| GET | `/v1/version` | Control-plane version (`0.2.0`) |
| GET | `/v1/clusters` | Cluster inventory and eligibility |
| POST | `/v1/clusters/register` | Register cluster (bearer token) |
| POST | `/v1/clusters/{clusterID}/heartbeat` | Report state and capacity (bearer token) |
| POST | `/v1/schedule` | Advisory cluster selection (bearer token) |
| GET | `/v1/deployments` | List in-memory deployment metadata |
| POST | `/v1/deployments` | Create in-memory deployment metadata |

OpenAPI: [`api/openapi/fluid-v1.yaml`](api/openapi/fluid-v1.yaml).

## Important design boundaries

- Kubernetes remains the infrastructure orchestrator; Fluid should not become a replacement container orchestrator.
- Keep compiler execution isolated from control-plane credentials.
- Treat build outputs as immutable artifacts bound to target triple and toolchain fingerprint.
- Cluster heartbeats are time-bounded; stale or draining clusters are excluded from placement.
- Hard health, capability, and resource checks run before scoring.
- v0.2 scheduling does not reserve resources. Add atomic leases before dispatching concurrent work.
- Keep the control plane on a trusted network. The shared bearer token is development bootstrap authentication, not production mTLS/RBAC.
- Do not transparently replay requests after response headers or body chunks have been committed.
- Treat webhook/background-job delivery as at-least-once and require idempotent handlers.

## Roadmap

- **v0.1:** native Rust toolchain foundation and Go control-plane starter.
- **v0.2:** cluster registry, agent heartbeat, capacity validation, and placement recommendation prototype.
- **v0.3:** Kubernetes/Knative adapter, durable registry, atomic reservations, dispatcher, and runtime worker integration.
- **v0.4:** concurrency-aware Fluid execution and streaming transport.
- **v0.5:** durable jobs/webhooks and production hardening.

See [`TODO.md`](TODO.md), [`ROADMAP.md`](ROADMAP.md), and [`ARCHITECTURE.md`](ARCHITECTURE.md).

## License

Apache-2.0. See [`LICENSE`](LICENSE).
