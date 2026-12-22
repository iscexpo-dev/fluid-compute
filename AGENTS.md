# Agent Engineering Instructions

These instructions are mandatory for automated contributors working in this repository.

## 1. Repository boundaries

- Keep the control plane in Go under `control-plane/`.
- Keep the native developer toolchain, compiler orchestration, protocol models, and Rust runtime SDK in the `rust/` Cargo workspace.
- Keep cluster providers, registry storage, and runtime adapters behind explicit interfaces.
- Do not move application/runtime source into the control plane or introduce cross-language import coupling.
- Do not introduce a custom container orchestrator. Prefer Kubernetes and established serverless primitives such as Knative.

## 2. Required workflow

1. Read `ARCHITECTURE.md`, `ROADMAP.md`, and the relevant package/crate README before changing a subsystem.
2. Identify the owning module and public contract before implementing a feature.
3. Add or update unit tests with every behavior change.
4. Add contract/integration tests when changing a public API, protocol frame, manifest, or CLI behavior.
5. Run narrow tests first, then full language-workspace checks when possible.
6. Update OpenAPI, docs, examples, `TODO.md`, and `CHANGELOG.md` when behavior changes.
7. Report exact commands run and checks that could not run; never claim unexecuted tests passed.

## 3. Rust requirements

- Use stable Rust and the workspace edition specified in `Cargo.toml`.
- Keep the CLI buildable on macOS, Linux, and Windows.
- Do not hardcode path separators or executable suffixes; use `std::path` and target metadata.
- Treat target triple, compiler version, Cargo.lock, features, profile, linker, and SDK as build inputs.
- Do not assume `rustup target add` installs a cross-linker or target system libraries.
- Do not run untrusted build scripts/procedural macros in a privileged control-plane process.
- Prefer structured errors with actionable context. Avoid panics for user input or external command failures.
- Keep request-specific data out of mutable global state.
- Any concurrent runtime implementation must document shared-state and cancellation semantics.

## 4. Go requirements

- Use the standard `net/http` stack unless a new dependency is justified in an ADR.
- Keep handlers small; put validation and state operations behind package-level interfaces.
- Validate request sizes and JSON payloads; reject unknown fields on versioned write endpoints.
- Return stable JSON error shapes and appropriate HTTP status codes.
- Keep time and storage dependencies injectable for deterministic tests.
- Protect internal cluster-agent and scheduler operations with explicit authentication; never silently enable them with an empty credential.
- Do not represent in-memory prototype state as durable, consistent across replicas, or highly available.
- Use context cancellation and graceful shutdown for long-running processes.

## 5. Cluster registry and scheduler requirements

- Treat cluster health, heartbeat freshness, state, region, capabilities, and hard resource limits as eligibility filters.
- Never allow weighted scoring to override hard eligibility constraints.
- Use deterministic tie-breaking so tests and incident analysis can reproduce placement decisions.
- Distinguish placement recommendations from atomic capacity reservations. Never imply a recommendation reserves capacity.
- Exclude `draining`, stale, future-dated, or under-capacity clusters from new placement.
- Cluster agents must not claim measured capacity when values are statically configured.
- Before production, replace shared bootstrap credentials with scoped cluster identity, mTLS/workload identity, rotation, and auditability.

## 6. Distributed systems and safety

- Bound queues, buffers, retries, connection counts, and concurrency.
- Health, tenant security, hard quotas, and resource limits are hard scheduler eligibility checks.
- Never transparently replay an invocation after response headers/body chunks have been committed.
- Assume webhook/job delivery is at-least-once; require idempotency for side effects.
- Do not promise exactly-once execution of external side effects.
- Treat cluster failover and stream reconnection as distinct capabilities.
- Do not expose build credentials, signing keys, or platform secrets to function build scripts.

## 7. API and protocol compatibility

- Version public HTTP routes and invocation protocol envelopes.
- Keep `api/openapi/fluid-v1.yaml` aligned with the handlers and serialized field names.
- Add compatibility tests when changing serialized fields or enum variants.
- Prefer additive changes. Document breaking changes and migration behavior.

## 8. Security

- Never commit credentials, tokens, private keys, or production endpoints.
- Do not expose the prototype cluster endpoints on an untrusted network.
- Validate artifact digests before execution.
- Do not weaken tenant isolation for convenience or benchmark results.
- Add tests for authorization boundaries and untrusted input whenever a feature touches them.

## 9. Completion report

Every implementation report must include:

- Summary of changes.
- Files/modules changed.
- Tests and commands actually executed.
- Known limitations and deferred work.
- API/configuration compatibility impact.
