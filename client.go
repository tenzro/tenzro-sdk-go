// Package tenzro is a minimal Go client for the Tenzro Network JSON-RPC API.
//
// v0 covers read-only ("open" in the node's rpc_gates.rs) methods plus
// submission of already-signed transactions. It contains no signing code.
package tenzro

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// Production endpoint and chain id.
const (
	DefaultEndpoint = "https://rpc.tenzro.com"
	DefaultChainID  = 13380 // 0x3444
)

// Client is a JSON-RPC client. It is safe for concurrent use.
type Client struct {
	endpoint   string
	chainID    uint64
	http       *http.Client
	maxRetries int
	backoff    time.Duration
	nextID     atomic.Uint64
}

// Option configures a Client.
type Option func(*Client)

// WithHTTPClient sets the underlying *http.Client.
func WithHTTPClient(h *http.Client) Option { return func(c *Client) { c.http = h } }

// WithRetries sets the number of retries (after the first attempt) for
// transient failures, and the initial backoff (doubled each retry).
func WithRetries(n int, initialBackoff time.Duration) Option {
	return func(c *Client) { c.maxRetries, c.backoff = n, initialBackoff }
}

// NewClient creates a client for endpoint and expected chainID.
func NewClient(endpoint string, chainID uint64, opts ...Option) *Client {
	c := &Client{
		endpoint:   endpoint,
		chainID:    chainID,
		http:       &http.Client{Timeout: 30 * time.Second},
		maxRetries: 3,
		backoff:    200 * time.Millisecond,
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// ChainID returns the chain id this client was configured with (no network call).
func (c *Client) ChainID() uint64 { return c.chainID }

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      uint64 `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params"`
}

type rpcResponse struct {
	Result json.RawMessage `json:"result"`
	Error  *RPCError       `json:"error"`
}

// Call performs a raw JSON-RPC call and decodes the result into out (may be nil).
func (c *Client) Call(ctx context.Context, method string, params any, out any) error {
	if params == nil {
		params = []any{}
	}
	body, err := json.Marshal(rpcRequest{"2.0", c.nextID.Add(1), method, params})
	if err != nil {
		return err
	}
	var lastErr error
	delay := c.backoff
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
			delay *= 2
		}
		retry, err := c.do(ctx, body, out)
		if err == nil {
			return nil
		}
		lastErr = err
		if !retry || ctx.Err() != nil {
			return err
		}
	}
	return lastErr
}

// do returns (transient, err).
func (c *Client) do(ctx context.Context, body []byte, out any) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return true, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return true, err
	}
	switch {
	case resp.StatusCode == http.StatusPaymentRequired:
		return false, &PaymentRequiredError{Body: data, Header: resp.Header.Clone()}
	case resp.StatusCode == 429 || resp.StatusCode == 502 || resp.StatusCode == 503 || resp.StatusCode == 504:
		return true, &HTTPError{resp.StatusCode, string(data)}
	case resp.StatusCode < 200 || resp.StatusCode > 299:
		return false, &HTTPError{resp.StatusCode, string(data)}
	}
	var r rpcResponse
	if err := json.Unmarshal(data, &r); err != nil {
		return false, fmt.Errorf("tenzro: decoding response: %w", err)
	}
	if r.Error != nil {
		return false, r.Error
	}
	if out == nil {
		return false, nil
	}
	if err := json.Unmarshal(r.Result, out); err != nil {
		return false, fmt.Errorf("tenzro: decoding result: %w", err)
	}
	return false, nil
}

func parseHexUint(s string) (uint64, error) {
	return strconv.ParseUint(strings.TrimPrefix(strings.TrimPrefix(s, "0x"), "0X"), 16, 64)
}

func parseHexBig(s string) (*big.Int, error) {
	n, ok := new(big.Int).SetString(strings.TrimPrefix(strings.TrimPrefix(s, "0x"), "0X"), 16)
	if !ok {
		return nil, fmt.Errorf("tenzro: invalid hex quantity %q", s)
	}
	return n, nil
}

func (c *Client) hexUint(ctx context.Context, method string, params any) (uint64, error) {
	var s string
	if err := c.Call(ctx, method, params, &s); err != nil {
		return 0, err
	}
	return parseHexUint(s)
}

// GetChainId calls eth_chainId (open).
func (c *Client) GetChainId(ctx context.Context) (uint64, error) {
	return c.hexUint(ctx, "eth_chainId", nil)
}

// GetBlockNumber calls tenzro_blockNumber (open).
func (c *Client) GetBlockNumber(ctx context.Context) (uint64, error) {
	return c.hexUint(ctx, "tenzro_blockNumber", nil)
}

// GetBalance calls tenzro_getBalance (open) and returns the balance in base units.
func (c *Client) GetBalance(ctx context.Context, address string) (*big.Int, error) {
	var s string
	if err := c.Call(ctx, "tenzro_getBalance", []any{address}, &s); err != nil {
		return nil, err
	}
	return parseHexBig(s)
}

// GetNonce calls tenzro_getNonce (open).
func (c *Client) GetNonce(ctx context.Context, address string) (uint64, error) {
	return c.hexUint(ctx, "tenzro_getNonce", []any{address})
}

// PeerCount calls tenzro_peerCount (open).
func (c *Client) PeerCount(ctx context.Context) (uint64, error) {
	return c.hexUint(ctx, "tenzro_peerCount", nil)
}

// GetStatus calls tenzro_getNodeStatus (open). (The TS SDK's nodeInfo() uses
// the same RPC; its getStatus() uses a REST /status endpoint not used here.)
func (c *Client) GetStatus(ctx context.Context) (*NodeStatus, error) {
	var st NodeStatus
	if err := c.Call(ctx, "tenzro_getNodeStatus", nil, &st); err != nil {
		return nil, err
	}
	return &st, nil
}

// ResolveDidDocument calls tenzro_resolveDidDocument (open) with {"did": did}.
// A DID unknown to the node yields an *RPCError.
func (c *Client) ResolveDidDocument(ctx context.Context, did string) (*DIDDocument, error) {
	var raw json.RawMessage
	if err := c.Call(ctx, "tenzro_resolveDidDocument", map[string]string{"did": did}, &raw); err != nil {
		return nil, err
	}
	d := &DIDDocument{Raw: raw}
	_ = json.Unmarshal(raw, d)
	return d, nil
}

// SendRawTransaction calls eth_sendRawTransaction (open) with an already
// signed, 0x-prefixed hex transaction and returns the transaction hash. This
// SDK never signs; produce the bytes with an external signer.
func (c *Client) SendRawTransaction(ctx context.Context, signedTxHex string) (string, error) {
	var h string
	if err := c.Call(ctx, "eth_sendRawTransaction", []any{signedTxHex}, &h); err != nil {
		return "", err
	}
	return h, nil
}
