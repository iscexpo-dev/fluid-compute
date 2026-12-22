# Contributing

1. Read `AGENTS.md` and `ARCHITECTURE.md` before making changes.
2. Open or identify an issue describing the problem and expected behavior.
3. Keep pull requests focused on one subsystem.
4. Add tests for changed behavior and contract changes.
5. Run formatting, lint, and tests for the language you changed.
6. Update docs and `TODO.md` where appropriate.

## Local checks

```bash
# Rust
cd rust
cargo fmt --all -- --check
cargo clippy --workspace --all-targets -- -D warnings
cargo test --workspace

# Go
cd ../control-plane
gofmt -w .
go test ./...
go vet ./...
```

Do not commit generated binaries, local build caches, credentials, or real environment secrets.
