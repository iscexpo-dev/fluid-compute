# Fluid Compute Architecture

## 1. Product boundary

Fluid Compute is a managed serverless execution layer for API routes, webhooks, streaming handlers, agent request handlers, and durable background work. Developers deploy immutable function revisions; Fluid selects eligible execution capacity and manages lifecycle, routing, and resource policy.

v0.1 is deliberately smaller: cross-platform Rust CLI/build orchestration, a Rust function interface, a versioned protocol model, and a Go control-plane API starter. It is not yet a production serverless platform.

## 2. Planes

### Control plane

Owns organizations, projects, function configuration, immutable deployment metadata, cluster registration, policy, quotas, and usage. The v0.1 Go service is a minimal HTTP API with in-memory state. PostgreSQL persistence, authentication, RBAC, reconciliation, and multi-region HA are future work.

### Data plane

Owns request ingress, region/cluster selection, instance selection, dispatch, response streaming, and workload execution. It must be independently deployable per region. A regional router should use cached deployment and capacity state rather than making a global control-plane round trip for every invocation.

## 3. v0.1 component ownership

| Component | Language | Responsibility | v0.1 status |
|---|---|---|---|
| `fluid-cli` | Rust | Native CLI commands | Implemented starter |
| `fluid-targets` | Rust | Host/target mapping | Implemented starter |
| `fluid-compiler` | Rust | Cargo build orchestration | Implemented starter |
| `fluid-protocol` | Rust | Versioned invocation frame types | Type model only; transport pending |
| `fluid-runtime` | Rust | Function request/response/context primitives | Implemented starter |
| Control-plane HTTP API | Go | Health, version, cluster/deployment endpoints | In-memory prototype |
| Global traffic manager | — | Region selection and failover | Planned |
| Regional router | — | HTTP routing and streaming proxy | Planned |
| Scheduler | — | Capacity-aware cluster/instance placement | Planned |
| Runtime supervisor | — | Instance lifecycle and warm pools | Planned |
| Durable event system | — | Webhooks and background jobs | Planned |

## 4. Request path (target architecture)

```text
Client
  -> Global traffic manager
  -> Regional router
  -> Regional cluster selector
  -> Function dispatcher
  -> Warm Rust function instance
  -> Streaming response proxy
  -> Client
```

The three load-balancing decisions are distinct:

1. Global: select a region using health, latency, deployment availability, and data locality.
2. Regional: select a healthy cluster using CPU, memory, queue depth, warm capacity, and tenant quota.
3. Instance: select an eligible warm instance under its hard concurrency limit; activate or create an instance if necessary.

Hard eligibility rules (health, security, tenant quota, resource limits) must not be overridden by a weighted score.

## 5. Execution model

- A function revision maps to an immutable artifact and runtime configuration.
- A runtime instance is scoped to one tenant and one function revision.
- Multiple requests may share an instance only when the runtime supports safe request-context isolation and concurrency-safe shared state.
- Soft concurrency targets trigger scaling recommendations; hard concurrency limits bound admission.
- Scale-to-zero is allowed only when the platform can safely reactivate the workload.
- CPU-bound workloads must not receive unbounded concurrency.
- Request queues must be bounded; reject overload explicitly instead of retaining unbounded work in memory.

## 6. Streaming contract

The protocol crate defines typed frame models for invocation start, request body chunks, response headers/body chunks, completion, cancellation, and errors. A production transport must add framing, authentication, flow control, deadlines, heartbeat, and reconnect behavior. Backpressure must propagate from the client to the runtime. Client disconnects should cancel work when the workload policy permits it.

An established stream cannot generally be moved transparently to a different cluster after connection failure. New requests can fail over; resumable streams require application-level checkpoints or reconnection semantics.

## 7. Rust toolchain model

- The CLI and compiler driver run natively on macOS, Linux, and Windows.
- `host` resolves to the running host target triple.
- Cross-compilation uses an explicit Rust target triple and requires the appropriate linker, SDK, and system libraries.
- Rust compilation runs in an isolated build environment without control-plane secrets.
- Cache keys include source digest, lockfile, toolchain, target, profile, features, linker/SDK identity, and build flags.
- Artifact metadata records target triple, toolchain version, source revision, and digest.
- v0.1 deploys only artifacts compatible with Linux compute workers.

## 8. Cluster strategy

Start with two independent Kubernetes clusters in one region. The cluster registry records cluster ID, region, health, capabilities, and observed capacity. Regional routing must avoid a single central scheduler hop per invocation. Clusters must be independently drainable and replaceable.

Knative Serving is the preferred initial serverless workload lifecycle integration. Kubernetes remains responsible for cluster and container orchestration. Fluid owns policy and cross-cluster placement intelligence rather than duplicating Kubernetes primitives.

## 9. Reliability contracts

- Existing healthy deployments should continue serving from cached data during a temporary control-plane outage, subject to cache validity policy.
- A failed cluster is removed from new-request eligibility after health detection.
- New requests can be routed elsewhere when a compatible replica exists.
- In-flight requests may fail during cluster loss; transparent replay is not guaranteed.
- Requests are not retried automatically after a response has started.
- Webhook/job delivery defaults to at-least-once with deduplication and idempotency support.
- Deployments use immutable revisions, readiness gates, gradual rollout, draining, and rollback.

## 10. Security boundaries

- Tenant isolation is enforced at process/container and network boundaries, not merely by Rust type conventions.
- Build workers are isolated and receive no production runtime secrets.
- Runtime credentials are scoped, short-lived where possible, and delivered only to authorized workloads.
- Enforce CPU, memory, disk, network, timeout, concurrency, and invocation quotas.
- Verify image/artifact digests and provenance before execution.
- Use mutual authentication for router/worker channels.

## 11. Deferred decisions

Database choice, global routing provider, durable messaging, container isolation strength, multi-region consistency, and billing dimensions require ADRs before production implementation. The current in-memory control-plane store is explicitly non-durable.
