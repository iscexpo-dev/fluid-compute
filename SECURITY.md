# Security Policy

Fluid Compute is experimental. Do not use this v0.1 scaffold to execute untrusted workloads in a production environment.

## Reporting

Please report vulnerabilities privately to the repository maintainers through GitHub Security Advisories when enabled. Include affected commit, reproduction details, impact, and suggested mitigation. Do not publish exploit details before a fix is available.

## Current limitations

- The control-plane prototype has no authentication or authorization.
- Deployment state is in memory and is not durable.
- No production worker isolation or mTLS transport exists yet.
- Build isolation and artifact signing are roadmap items.
