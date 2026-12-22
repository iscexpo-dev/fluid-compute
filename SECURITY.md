# Security Policy

Fluid Compute v0.2 is an experimental development prototype. Do not use it to execute untrusted workloads or to provide production compute services.

## Reporting

Please report vulnerabilities privately to the repository maintainers through GitHub Security Advisories when enabled. Include the affected commit, reproduction details, impact, and suggested mitigation. Do not publish exploit details before a fix is available.

## Current limitations

- The control-plane deployment and cluster registries are in memory and are not durable or suitable for multiple control-plane replicas.
- Cluster registration, heartbeat, and scheduling routes use a shared bearer bootstrap secret (minimum 32 characters); this is not production mTLS, per-cluster identity, RBAC, or credential rotation.
- The cluster agent reports operator-configured capacity values; it does not measure Kubernetes node/pod capacity.
- Scheduling returns a placement recommendation only; it does not reserve capacity or dispatch workloads.
- No production worker isolation or router/worker mTLS transport exists yet.
- Build isolation, artifact signing, provenance, and verified artifact execution are incomplete.

## Deployment guidance

Keep the prototype control plane bound to loopback or a private development network. Never commit tokens, private keys, credentials, or live cluster endpoints. Generate a local token with `openssl rand -hex 32` and pass it through environment variables rather than repository files.
