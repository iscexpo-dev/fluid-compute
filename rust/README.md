# Rust workspace

This workspace contains the native Fluid CLI, target registry, Cargo build driver, invocation protocol models, and Rust function SDK primitives.

```bash
cargo fmt --all -- --check
cargo test --workspace
cargo clippy --workspace --all-targets -- -D warnings
```

The CLI is designed to build natively on macOS, Linux, and Windows. Target compilation is explicit; a target triple does not guarantee the host has the necessary linker/SDK installed.
