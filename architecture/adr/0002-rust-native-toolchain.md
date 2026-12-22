# ADR-0002: Rust-native cross-platform developer toolchain

- Status: Accepted
- Date: 2026-12-22

## Context

The developer experience must work natively on macOS, Linux, and Windows, while the initial production compute workers target Linux.

## Decision

Use the official stable Rust toolchain (`rustc`, Cargo, rustup) and build a Fluid CLI/compiler driver in Rust. Support host builds plus an allow-listed target registry. Use explicit target triples for cross-compilation and report missing linkers/SDKs as actionable errors.

## Consequences

- Native CLI CI runs on all three desktop operating systems.
- Cross-compilation is not guaranteed merely by installing a Rust target component.
- Production runtime compatibility is separate from developer-host compilation support.
