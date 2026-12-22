# Agent Engineering Instructions

These instructions are mandatory for automated contributors working in this repository.

## 1. Repository boundaries

- Keep the control plane in Go under `control-plane/`.
- Keep the native developer toolchain, compiler orchestration, protocol models, and Rust runtime SDK in the `rust/` Cargo workspace.
- Keep runtime adapters and cluster-provider integrations behind explicit interfaces.
- Do not move application/runtime source into the control plane or introduce cross-language import coupling.
- Do not introduce a custom container orchestrator. Prefer Kubernetes and established serverless primitives.

## 2. Required workflow

1. Read `ARCHITECTURE.md`, `ROADMAP.md`, and the relevant crate/package README before changing a subsystem.
2. Identify the owning module and its public contract before implementing a feature.
3. Add or update unit tests with each behavior change.
4. Add contract/integration tests when changing a public API, protocol frame, manifest, or CLI behavior.
5. Run the narrowest relevant tests, then the full language workspace checks when possible.
6. Update documentation, examples, and `TODO.md` when scope or behavior changes.
7. Report exact commands run and any checks that could not run; never claim unexecuted tests passed.

## 3. Rust requirements

- Use stable Rust and the workspace edition specified in `Cargo.toml`.
- Keep the CLI buildable on macOS, Linux, and Windows.
- Do not hardcode path separators or executable suffixes; use `std::path` and target metadata.
- Treat target triple, compiler version, Cargo.lock, features, profile, linker, and SDK as build inputs.
- Do not assume `rustup target add` installs a cross-linker or target system libraries.
- Do not run untrusted build scripts/procedural macros in a privileged control-plane process.
- Prefer structured errors with actionable context. Avoid panics for user input or external command failures.
- Keep request-specific data out of mutable global state.
- Any concurrent runtime implementation must document its shared-state and cancellation semantics.

## 4. Go requirements

- Use the standard `net/http` stack unless a new dependency is justified in an ADR.
- Keep handlers small; put validation and state operations behind package-level interfaces.
- Validate request sizes and JSON payloads.
- Return stable JSON error shapes and appropriate HTTP status codes.
- Do not represent in-memory prototype state as durable or highly available.
- Use context cancellation and graceful shutdown for server lifecycle.

## 5. Distributed systems and safety

- Bound queues, buffers, retries, connection counts, and concurrency.
- Health, tenant security, hard quotas, and resource limits are hard scheduler eligibility checks.
- Never transparently replay an invocation after response headers/body chunks have been committed.
- Assume webhook/job delivery is at-least-once; require idempotency for side effects.
- Do not promise exactly-once execution of external side effects.
- Treat cluster failover and stream reconnection as distinct capabilities.
- Do not expose build credentials, signing keys, or platform secrets to function build scripts.

## 6. API and protocol compatibility

- Version public HTTP routes and invocation protocol envelopes.
- Add compatibility tests when changing serialized fields or enum variants.
- Prefer additive changes. Document breaking changes and migration behavior.
- Keep OpenAPI and implementation aligned.

## 7. Security

- Never commit credentials, tokens, private keys, or production endpoints.
- Validate artifact digests before execution.
- Do not weaken tenant isolation for convenience or benchmark results.
- Add tests for authorization boundaries and untrusted input whenever a feature touches them.

## 8. Completion report

Every implementation report must include:

- Summary of changes.
- Files/modules changed.
- Tests and commands actually executed.
- Known limitations and deferred work.
- Any API/configuration compatibility impact.
