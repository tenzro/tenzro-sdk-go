# Contributing

Issues and pull requests are welcome.

- Run `gofmt -l .`, `go vet ./...` and `go test ./...` before opening a PR.
- Live-node tests run only when `TENZRO_RPC_URL` is set; keep them skipping otherwise.
- Only add methods that are classified "open" in the node's `rpc_gates.rs`, with a typed result and a test.
- Never add code that embeds or generates a raw private key; signing goes through the `Signer` interface.
- Report security issues privately, see SECURITY.md.
