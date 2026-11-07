# tenzro-sdk-go

A minimal Go client for the [Tenzro Network](https://github.com/tenzro/tenzro-network) JSON-RPC API. Status: **v0, pre-release**. It is a small, tested core, not a port of the full TypeScript/Rust SDK surface.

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

## Implemented methods

All are classified "open" in the node's `rpc_gates.rs` (callable without a key).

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

Every call takes a `context.Context`. Transient failures (network errors, HTTP 429/502/503/504) are retried with exponential backoff (`WithRetries`). JSON-RPC errors are `*RPCError`.

## Payment-gated calls (x402/MPP)

An HTTP 402 response is returned as `*PaymentRequiredError` (raw body and headers attached; test with `tenzro.IsPaymentRequired(err)`). It is never retried. The payment flow itself is **not** implemented in v0.

## Signing

The `Signer` interface describes "something that can sign". There is deliberately **no implementation that holds a raw key**: real signing belongs to passkey, key-holder or TPM backends outside this module. No method here signs; `SendRawTransaction` accepts bytes signed elsewhere.

## Tests

```sh
go test ./...                                              # live tests skip
TENZRO_RPC_URL=http://127.0.0.1:28545 go test -v ./...     # against a dev node
```

## Related

[tenzro-network](https://github.com/tenzro/tenzro-network) and the sibling SDKs in the [tenzro](https://github.com/tenzro) organization.

Apache-2.0.
