.PHONY: check rust-check go-check fmt

check: rust-check go-check

rust-check:
	cd rust && cargo fmt --all -- --check
	cd rust && cargo test --workspace
	cd rust && cargo clippy --workspace --all-targets -- -D warnings

go-check:
	cd control-plane && test -z "$$(gofmt -l .)"
	cd control-plane && go test ./...
	cd control-plane && go vet ./...

fmt:
	cd rust && cargo fmt --all
	cd control-plane && gofmt -w .
