# tenzro-sdk-go

The official Tenzro SDK for Go: a JSON-RPC client for the [Tenzro Network](https://tenzro.com), the open network for the machine economy (chain id 13380 / `0x3444`).

## Install

```sh
go get github.com/tenzro/tenzro-sdk-go
```

## Quickstart

```go
c := tenzro.NewClient("https://rpc.tenzro.com", tenzro.DefaultChainID) // 13380 / 0x3444
ctx := context.Background()

id, _ := c.GetChainId(ctx)
bal, _ := c.GetBalance(ctx, "0x0000000000000000000000000000000000000001")
st, _ := c.GetStatus(ctx)
fmt.Println(id, bal, st.State, st.BlockHeight)
```

Runnable version: `TENZRO_RPC_URL=http://127.0.0.1:28545 go run ./examples/basic`

## Methods

Every call takes a `context.Context`. Transient failures (network errors, HTTP 429/502/503/504) are retried with exponential backoff (`WithRetries`). JSON-RPC errors are `*RPCError`.

| Go method | RPC method |
|---|---|
| `GetChainId` | `eth_chainId` |
| `GetBlockNumber` | `tenzro_blockNumber` |
| `GetBalance` | `tenzro_getBalance` |
| `GetNonce` | `tenzro_getNonce` |
| `PeerCount` | `tenzro_peerCount` |
| `GetStatus` | `tenzro_getNodeStatus` |
| `ResolveDidDocument` | `tenzro_resolveDidDocument` |
| `SendRawTransaction` | `eth_sendRawTransaction` (pre-signed bytes only) |
| `Call` | any method, raw escape hatch |

An HTTP 402 response from a payment-gated call (x402/MPP) comes back as `*PaymentRequiredError` (raw body and headers attached, never retried); test with `tenzro.IsPaymentRequired(err)`.

Signing is deliberately external: the `Signer` interface describes "something that can sign," with no implementation that holds a raw key — real signing goes through a passkey, key-holder or TPM backend. `SendRawTransaction` accepts bytes signed elsewhere.

## Compatibility

Tested against a live Tenzro node (`go test`, 7 Nov 2026): chain id, status, typed RPC errors, typed HTTP 402, and retry-on-5xx all verified. Not yet implemented: blocks, transaction history, gas/fee reads, the payment flow beyond surfacing the 402, and the remaining DID methods beyond `resolveDidDocument` — the generic `Call` method reaches any RPC method in the meantime.

## Tests

```sh
go test ./...                                              # live tests skip
TENZRO_RPC_URL=http://127.0.0.1:28545 go test -v ./...     # against a live node
```

## Links

[tenzro-network](https://github.com/tenzro/tenzro-network) (the protocol and node) and the other official SDKs in the [tenzro](https://github.com/tenzro) organization (TypeScript, Rust, Python, C/C++, Swift, Kotlin, .NET).

Apache-2.0.
