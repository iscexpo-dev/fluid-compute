# ADR-0003: Reuse Kubernetes and Knative for execution infrastructure

- Status: Proposed
- Date: 2026-12-22

## Context

Fluid needs multi-cluster container placement and serverless instance lifecycle but should not duplicate a full container orchestrator.

## Decision

Use Kubernetes for cluster orchestration and evaluate Knative Serving as the initial function lifecycle/autoscaling adapter. Fluid owns cross-cluster placement policy, routing intelligence, developer API, runtime protocol, and metering.

## Consequences

- Faster path to a working multi-cluster MVP.
- Kubernetes and Knative versions become compatibility inputs.
- Provider-specific behavior must remain behind adapters.
