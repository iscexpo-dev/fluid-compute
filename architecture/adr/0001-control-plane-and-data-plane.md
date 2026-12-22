# ADR-0001: Separate control plane and data plane

- Status: Accepted
- Date: 2026-12-22

## Context

A centralized control plane is appropriate for deployment and policy changes, but request routing must remain low-latency and resilient to temporary control-plane outages.

## Decision

Separate global control-plane APIs/controllers from regional routing and execution. Regional routers maintain bounded, refreshed caches of deployment and capacity state. Do not call a global scheduler synchronously for every invocation.

## Consequences

- Control plane and data plane can scale and fail independently.
- Cache freshness and reconciliation become explicit design concerns.
- Regional control-plane connectivity failures need defined stale-config behavior.
