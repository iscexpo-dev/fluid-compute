# Fluid Compute control plane (v0.2)

The Go control-plane prototype now includes an in-memory cluster registry, authenticated cluster registration/heartbeat endpoints, a health-aware placement selector, and a small cluster-agent process. It remains a development prototype: state is not persistent, cluster capacity is configured rather than discovered from Kubernetes, and scheduling returns a placement recommendation without reserving resources or dispatching an invocation.

## Run tests

```bash
gofmt -w .
go test -race ./...
go vet ./...
```

## Run the control plane

Generate a local-only shared secret (at least 32 characters):

```bash
export FLUID_CLUSTER_TOKEN="$(openssl rand -hex 32)"
export FLUID_LISTEN_ADDR="127.0.0.1:8080"
go run ./cmd/fluid-control-plane
```

The cluster-agent and scheduler endpoints return `503` until `FLUID_CLUSTER_TOKEN` is configured. Keep the service bound to a trusted network. The shared bearer token is a bootstrap mechanism for this prototype, not a substitute for production mTLS, scoped identities, rotation, or RBAC.

## Register a development cluster

In a second terminal, configure a cluster agent:

```bash
export FLUID_CONTROL_PLANE_URL="http://127.0.0.1:8080"
export FLUID_CLUSTER_TOKEN="<same-local-secret>"
export FLUID_CLUSTER_ID="dev-cluster-a"
export FLUID_CLUSTER_NAME="Development Cluster A"
export FLUID_CLUSTER_REGION="local"
export FLUID_CLUSTER_ENDPOINT="http://127.0.0.1:9001"
export FLUID_CLUSTER_CAPABILITIES="linux-x86_64,rust"
export FLUID_CLUSTER_CPU_CAPACITY_MILLI=4000
export FLUID_CLUSTER_CPU_AVAILABLE_MILLI=3500
export FLUID_CLUSTER_MEMORY_CAPACITY_BYTES=8589934592
export FLUID_CLUSTER_MEMORY_AVAILABLE_BYTES=6442450944
export FLUID_CLUSTER_MAX_CONCURRENT=100
export FLUID_CLUSTER_HEARTBEAT_INTERVAL=15s

go run ./cmd/fluid-cluster-agent
```

Run a second agent in another terminal with a different `FLUID_CLUSTER_ID`, endpoint, and capacity to simulate a second independent cluster. The v0.2 agent reports configured capacity values; it does not yet inspect a Kubernetes API or launch workloads.

## Inspect cluster inventory

```bash
curl http://127.0.0.1:8080/v1/clusters
```

Each cluster response includes `heartbeat_fresh` and `eligible`. A cluster is eligible only when it is in `ready` state and its heartbeat age is within `FLUID_CLUSTER_HEARTBEAT_TTL` (default `45s`). A `draining` cluster remains visible but is excluded from placement.

## Request a placement recommendation

```bash
curl -X POST http://127.0.0.1:8080/v1/schedule \
  -H "Authorization: Bearer <same-local-secret>" \
  -H 'Content-Type: application/json' \
  -d '{
    "region": "local",
    "cpu_request_milli": 500,
    "memory_request_bytes": 536870912,
    "required_capabilities": ["linux-x86_64", "rust"]
  }'
```

The selector excludes stale, draining, resource-constrained, wrong-region, and capability-incompatible clusters. Among eligible candidates it selects the greatest normalized free-capacity score and breaks exact ties by cluster ID for deterministic tests.

**Important:** `reservation_created` is always `false` in v0.2. This API does not lock capacity, so it must not be used as a concurrent admission-control guarantee. A future dispatcher must add atomic leases/reservations before executing work.

## HTTP endpoints

| Method | Path | Purpose |
|---|---|---|
| GET | `/healthz` | Liveness |
| GET | `/readyz` | Readiness |
| GET | `/v1/version` | Service version (`0.2.0`) |
| GET | `/v1/clusters` | Cluster inventory and heartbeat freshness |
| POST | `/v1/clusters/register` | Register a cluster (bearer token) |
| POST | `/v1/clusters/{clusterID}/heartbeat` | Update state and capacity (bearer token) |
| POST | `/v1/schedule` | Select an eligible cluster (bearer token; no reservation) |
| GET | `/v1/deployments` | List in-memory deployment metadata |
| POST | `/v1/deployments` | Create in-memory deployment metadata |

## Environment variables

### Control plane

- `FLUID_LISTEN_ADDR` (default `127.0.0.1:8080`)
- `FLUID_CLUSTER_TOKEN` (required to enable internal cluster/scheduler routes; minimum 32 characters)
- `FLUID_CLUSTER_HEARTBEAT_TTL` (default `45s`)

### Cluster agent

- `FLUID_CONTROL_PLANE_URL`
- `FLUID_CLUSTER_TOKEN`
- `FLUID_CLUSTER_ID`, `FLUID_CLUSTER_NAME`, `FLUID_CLUSTER_REGION`, `FLUID_CLUSTER_ENDPOINT`
- `FLUID_CLUSTER_CAPABILITIES` (comma-separated; default `linux-x86_64,rust`)
- `FLUID_CLUSTER_CPU_CAPACITY_MILLI` / `FLUID_CLUSTER_CPU_AVAILABLE_MILLI`
- `FLUID_CLUSTER_MEMORY_CAPACITY_BYTES` / `FLUID_CLUSTER_MEMORY_AVAILABLE_BYTES`
- `FLUID_CLUSTER_MAX_CONCURRENT` (default `100`)
- `FLUID_CLUSTER_HEARTBEAT_INTERVAL` (default `15s`)

Do not expose the development endpoints publicly. Production deployment requires TLS/mTLS, per-cluster credentials, durable registry storage, replay protection, RBAC, and Kubernetes-backed capacity discovery.
