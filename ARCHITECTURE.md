# Fluid Compute Architecture

## 1. Product boundary

Fluid Compute is a managed serverless execution layer for API routes, webhooks, streaming handlers, agent request handlers, and durable background work. Developers deploy immutable function revisions; Fluid selects eligible execution capacity and manages lifecycle, routing, and resource policy.

v0.2 advances the foundation with a cluster registry, heartbeat freshness, draining state, a capacity-aware placement selector, and a cluster-agent process. It remains a prototype: the registry is in-memory, capacity is operator-configured, placement does not reserve resources, and no invocation is dispatched to a worker yet.

## 2. Planes

### Control plane

Owns organizations, projects, function configuration, immutable deployment metadata, cluster registration, policies, quotas, and usage. The current Go service provides health/version, in-memory deployment metadata, in-memory cluster registration, heartbeat freshness, and an advisory cluster placement endpoint. Durable persistence, full authentication/RBAC, reconciliation, and multi-region HA remain future work.

### Data plane

Will own request ingress, region/cluster selection, instance selection, dispatch, response streaming, and workload execution. It must be independently deployable per region. A regional router should use cached deployment and capacity state rather than making a global control-plane round trip for every invocation. The v0.2 selector is not yet a router or data plane.

## 3. v0.2 component ownership

| Component | Language | Responsibility | v0.2 status |
|---|---|---|---|
| `fluid-cli` | Rust | Native developer CLI | Starter implemented |
| `fluid-targets` | Rust | Host/target mapping | Starter implemented |
| `fluid-compiler` | Rust | Cargo build orchestration | Starter implemented |
| `fluid-protocol` | Rust | Versioned invocation frame types | Type model only; transport pending |
| `fluid-runtime` | Rust | Function request/response/context primitives | Starter implemented |
| Control-plane HTTP API | Go | Version, deployments, cluster inventory/registration/heartbeat, placement endpoint | In-memory prototype |
| Cluster registry | Go | Registration, validation, heartbeat, capacity snapshots | Implemented in memory |
| Cluster agent | Go | Register and periodically report configured capacity | Implemented prototype |
| Placement selector | Go | Filter unhealthy/incompatible/under-capacity clusters and score eligible clusters | Implemented advisory selector |
| Kubernetes/Knative adapter | Go | Observe/deploy real workloads and clusters | Planned |
| Regional router/dispatcher | Go or Rust | Route and dispatch requests | Planned |
| Runtime supervisor | Rust | Worker lifecycle and warm pools | Planned |
| Durable event system | — | Webhooks and background jobs | Planned |

## 4. v0.2 cluster model

A cluster record contains:

- Stable cluster ID, name, region, and endpoint.
- Advertised capabilities (for example `linux-x86_64` and `rust`).
- State: `ready` or `draining`.
- CPU capacity/available millicores.
- Memory capacity/available bytes.
- Maximum concurrent invocations and current in-flight count.
- Registration and last-heartbeat timestamps.

The development cluster agent reports these values from configuration. They are not live Kubernetes node metrics. The next Kubernetes adapter must replace static values with authenticated, measured capacity snapshots and must report capacity freshness explicitly.

## 5. Heartbeat and eligibility contract

A cluster is eligible only when all conditions are true:

1. Its state is `ready`.
2. Its last heartbeat is not in the future and is no older than the configured TTL (45 seconds by default).
3. It matches any requested region.
4. It advertises every required capability.
5. Its reported CPU and memory headroom satisfy the request.
6. Its in-flight count is below its reported hard concurrency maximum.

A draining cluster remains visible in inventory but is not eligible for new placement decisions. A stale cluster is also visible, but it is not eligible.

## 6. Placement scoring

Eligibility rules are hard filters and cannot be outweighed by a high score. Eligible clusters are scored using normalized remaining resources after the requested allocation:

```text
cpu_headroom         = (cpu_available - cpu_request) / cpu_capacity
memory_headroom      = (memory_available - memory_request) / memory_capacity
concurrency_headroom = (max_concurrent - in_flight) / max_concurrent

score = 0.4 * cpu_headroom
      + 0.4 * memory_headroom
      + 0.2 * concurrency_headroom
```

The selector chooses the highest score and breaks score ties by cluster ID for deterministic behavior. The weights are an initial policy, not a universal optimum; production policy must be benchmarked against workload classes and observed contention.

**No reservation is created in v0.2.** The API explicitly returns `reservation_created: false`. Concurrent calls can select the same reported capacity. Do not dispatch work based on this response as if it were an atomic admission decision. v0.3 must introduce a capacity lease/reservation transaction with expiry and release semantics before execution dispatch.

## 7. Internal API security

Cluster registration, heartbeat, and scheduling endpoints require an `Authorization: Bearer ...` header. The development service requires a token of at least 32 characters via `FLUID_CLUSTER_TOKEN`. The shared token is a bootstrap boundary for local/trusted environments only. It is not production mTLS, per-cluster identity, credential rotation, or RBAC. Keep the service on a private network; production work must add mutual TLS or workload identity, scoped tokens, replay protection, and audit events.

## 8. Request path (target architecture)

```text
Client
  -> Global traffic manager
  -> Regional router
  -> Regional cluster selector
  -> Capacity reservation / admission controller
  -> Function dispatcher
  -> Warm Rust function instance
  -> Streaming response proxy
  -> Client
```

The three load-balancing decisions are distinct:

1. Global: select a region using health, latency, deployment availability, and data locality.
2. Regional: select a healthy cluster using capacity, queue depth, locality, and tenant quota.
3. Instance: select a warm instance under its hard concurrency limit; activate or create an instance if necessary.

The v0.2 `POST /v1/schedule` route implements only a local cluster-level placement recommendation.

## 9. Rust toolchain model

- The CLI and compiler driver run natively on macOS, Linux, and Windows.
- `host` resolves to the running host target triple.
- Cross-compilation uses an explicit Rust target triple and requires the appropriate linker, SDK, and system libraries.
- Rust compilation runs in an isolated build environment without control-plane secrets.
- Cache keys must include source digest, lockfile, toolchain, target, profile, features, linker/SDK identity, and build flags.
- Artifact metadata must record target triple, toolchain version, source revision, and digest.
- Initial compute worker target is Linux; macOS/Windows native CLI support does not imply production execution workers on those operating systems.

## 10. Streaming and execution contracts

The protocol crate defines typed frame models for invocation start, request body chunks, response headers/body chunks, completion, cancellation, and errors. A production transport must add framing, authentication, flow control, deadlines, heartbeat, and reconnect behavior. Backpressure must propagate from the client to the runtime. Client disconnects should cancel work when workload policy permits.

An established stream cannot generally be moved transparently to a different cluster after connection failure. New requests can fail over; resumable streams require application-level checkpoints or reconnection semantics.

## 11. Reliability and deferred work

- Existing healthy deployments should continue serving from cached data during a temporary control-plane outage, subject to cache validity policy.
- A failed/stale cluster is excluded from new placement after the heartbeat TTL elapses.
- New requests can be routed elsewhere only when a compatible cluster has a real deployment replica.
- In-flight requests may fail during cluster loss; transparent replay is not guaranteed.
- Requests are not retried automatically after a response has started.
- Webhook/job delivery defaults to at-least-once with deduplication and idempotency support.
- Deployments use immutable revisions, readiness gates, gradual rollout, draining, and rollback.
- v0.2 registry and deployment state are in-memory and are not safe for multi-replica control-plane deployments.
