# tenzro-sdk-go

The official Tenzro SDK for Go: a JSON-RPC client for the [Tenzro Network](https://tenzro.com), the open network for the machine economy (chain id 13380 / `0x3444`). Version 0.2.4: ML-DSA-65 account signing, held to the shared signing vectors.

Requires Go 1.27 or newer (`crypto/mldsa`).

## Install

```sh
go get github.com/tenzro/tenzro-sdk-go
```

## Quickstart

```go
c := tenzro.NewClient("https://rpc.tenzro.xyz", tenzro.DefaultChainID) // 13380 / 0x3444
ctx := context.Background()

id, _ := c.GetChainId(ctx)
bal, _ := c.GetBalance(ctx, "0x0000000000000000000000000000000000000001")
st, _ := c.GetStatus(ctx)
fmt.Println(id, bal, st.State, st.BlockHeight)
```

Runnable: `go run ./examples/basic` (reads from `https://rpc.tenzro.xyz`; set `TENZRO_RPC_URL` for another endpoint).

## Signing

```go
key, _ := tenzro.NewAccountKey(seed32)        // ML-DSA-65 account key from a 32-byte seed
addr := key.Address()                          // 0x + 20-byte account address
tx := &tenzro.Transaction{ChainID: 13380, Nonce: nonce, GasLimit: 21000, GasPrice: 1_000_000_000,
    Timestamp: nowMs, ValidUntil: nowMs + 300_000, Amount: big.NewInt(1)} // set From and To (32 bytes)
hash, err := c.SendTransaction(ctx, key, tx)   // signs the transaction hash and submits it
```

`go run ./examples/sign` signs a transfer against the live network without sending it. Signatures are ML-DSA-65 over the message representative for the `tenzro/tx` context; `tenzro.VerifySignature`, `MessageRepresentative` and `AccountAddress` expose the format. The tests check the representative, the account address, the transaction hash, the request body and a signature made by another implementation against `fixtures/signing/composite.txt`, and a signature made here verifies in Node's ML-DSA-65.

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

`AccountKey` signs with a software seed; the `Signer` interface describes a passkey, key-holder or TPM backend that unlocks or replaces it. `SendRawTransaction` accepts bytes signed elsewhere. The SLH-DSA second leg is not produced by this SDK; the chain accepts transactions from a key without one until the account enrols it.

## Compatibility

Tested against a live Tenzro node (`go test`): chain id, status, typed RPC errors, typed HTTP 402, and retry-on-5xx all verified. Not yet implemented: blocks, transaction history, gas/fee reads, the payment flow beyond surfacing the 402, and the remaining DID methods beyond `resolveDidDocument` — the generic `Call` method reaches any RPC method in the meantime.

## Tests

```sh
go test ./...                                              # live tests skip
TENZRO_RPC_URL=https://rpc.tenzro.xyz go test -v ./...     # against the live network
```

## Links

[tenzro-network](https://github.com/tenzro/tenzro-network) (the protocol and node) and the other official SDKs in the [tenzro](https://github.com/tenzro) organization (TypeScript, Rust, Python, C/C++, Swift, Kotlin, .NET).

Apache-2.0.
