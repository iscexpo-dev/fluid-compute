# Fluid Compute

**Fluid Compute v0.1** is an early, multi-cluster serverless compute platform scaffold. It separates a Go control plane from a Rust-native developer toolchain and function runtime, with Linux compute clusters as the initial deployment target.

> Status: experimental scaffold. The Rust CLI, target detection, build driver, protocol types, function SDK primitives, and Go control-plane API are starter implementations. Kubernetes scheduling, multi-cluster routing, durable queues, production streaming transport, authentication, and persistent storage are roadmap work—not implemented features.

## v0.1 goals

- Native `fluid` CLI builds and runs on macOS, Linux, and Windows.
- Rust functions compile for the developer's host or an explicitly selected target triple.
- Rust runtime primitives and a versioned router/worker message contract exist in the workspace.
- A small Go control-plane service exposes health, version, cluster inventory, and in-memory deployment endpoints.
- CI validates Rust on Linux/macOS/Windows and Go on Linux.
- Linux x86_64 is the first execution target for compute workers.

## Architecture

```text
Developer workstation (macOS / Linux / Windows)
  fluid CLI (Rust)
    ├── host and target detection
    ├── Cargo / rustc build orchestration
    └── artifact metadata
             |
             v
       OCI packaging (planned)
             |
             v
Go control plane  ---> cluster registry / deployment API
             |
             v
Regional router ---> scheduler ---> Linux compute clusters (planned)
                                      └── Rust function runtime
```

The control plane manages configuration and deployment state. The data plane is designed to route and execute invocations regionally; requests should not synchronously depend on a central scheduler for every invocation.

## Repository layout

```text
control-plane/        Go control-plane HTTP API
rust/                 Rust workspace
  crates/
    fluid-cli/        Cross-platform developer CLI
    fluid-targets/    Host and target-triple registry
    fluid-compiler/   Cargo build orchestration
    fluid-protocol/   Versioned router/worker frame types
    fluid-runtime/    Rust function SDK primitives
examples/             Example Rust function
api/openapi/           HTTP API contract
architecture/          Architecture decision records
.github/workflows/     Cross-platform CI
```

## Prerequisites

- Rust stable toolchain with `rustfmt` and `clippy` (`rustup`, `cargo`, `rustc`).
- Go 1.23 or newer for the control plane.
- A platform linker and SDK for the target being compiled. Cross-target compilation may require additional system toolchains beyond `rustup target add`.

## Quick start

### Build and test the Rust workspace

```bash
cd rust
cargo fmt --all -- --check
cargo test --workspace
cargo clippy --workspace --all-targets -- -D warnings
cargo run -p fluid-cli -- rust doctor
cargo run -p fluid-cli -- rust targets
```

### Build the example function

```bash
cd rust
cargo run -p fluid-cli -- build \
  --manifest-path ../examples/rust-http-function/Cargo.toml \
  --target host \
  --release
```

To compile for a Linux x86_64 GNU target from a compatible host:

```bash
rustup target add x86_64-unknown-linux-gnu
cargo run -p fluid-cli -- build \
  --manifest-path ../examples/rust-http-function/Cargo.toml \
  --target x86_64-unknown-linux-gnu \
  --release
```

A target component alone does not provide a cross-linker, C toolchain, or target system libraries. Install and configure those for the host/target combination before cross-compiling.

### Run the Go control plane

```bash
cd control-plane
 go run ./cmd/fluid-control-plane
```

The service listens on `127.0.0.1:8080` by default. Override with `FLUID_LISTEN_ADDR`.

```bash
curl http://127.0.0.1:8080/healthz
curl http://127.0.0.1:8080/v1/version
curl http://127.0.0.1:8080/v1/clusters
```

## Current API endpoints

| Method | Path | Purpose |
|---|---|---|
| GET | `/healthz` | Liveness check |
| GET | `/readyz` | Readiness check |
| GET | `/v1/version` | Service version |
| GET | `/v1/clusters` | Registered clusters (in-memory prototype) |
| GET | `/v1/deployments` | List deployment records |
| POST | `/v1/deployments` | Create an in-memory deployment record |

The deployment endpoint validates and records metadata only. It does not build images, publish artifacts, or schedule workloads yet.

## Supported Rust targets

The initial target registry covers common developer hosts and Linux execution targets:

- `aarch64-apple-darwin`
- `x86_64-apple-darwin`
- `x86_64-unknown-linux-gnu`
- `aarch64-unknown-linux-gnu`
- `x86_64-pc-windows-msvc`
- `aarch64-pc-windows-msvc`
- `x86_64-pc-windows-gnu`

The Rust project's support tier and the actual ability to link/run an artifact depend on the toolchain and host SDK. Fluid CI validates native CLI builds on all three desktop operating systems. Production function execution starts with Linux workers; macOS and Windows workers are not part of v0.1.

## Design boundaries

- Use Kubernetes for worker/cluster orchestration; do not build a container orchestrator from scratch.
- Keep compiler execution isolated from control-plane credentials.
- Treat build outputs as immutable artifacts and bind them to a target triple and toolchain fingerprint.
- Reuse warm function instances only within a deliberate tenant isolation boundary.
- Apply bounded admission queues and hard concurrency/resource limits.
- Do not transparently replay a request after response headers or body chunks have been sent.
- Treat webhook and background-job delivery as at-least-once; require idempotent handlers.

## Roadmap

See [`TODO.md`](TODO.md), [`ROADMAP.md`](ROADMAP.md), and [`ARCHITECTURE.md`](ARCHITECTURE.md).

## License

Apache-2.0. See [`LICENSE`](LICENSE).
