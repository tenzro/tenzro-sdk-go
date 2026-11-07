package tenzro

import (
	"errors"
	"fmt"
	"net/http"
)

// RPCError is a JSON-RPC error object returned by the node.
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *RPCError) Error() string { return fmt.Sprintf("tenzro: rpc error %d: %s", e.Code, e.Message) }

// PaymentRequiredError is returned when the server answers HTTP 402
// (x402/MPP payment-gated call). The SDK does not perform the payment flow in
// v0; the raw body and headers are surfaced so the caller can act on them.
type PaymentRequiredError struct {
	Body   []byte
	Header http.Header
}

func (e *PaymentRequiredError) Error() string {
	return "tenzro: payment required (HTTP 402): " + string(e.Body)
}

// IsPaymentRequired reports whether err is (or wraps) a *PaymentRequiredError.
func IsPaymentRequired(err error) bool {
	var p *PaymentRequiredError
	return errors.As(err, &p)
}

// HTTPError is a non-2xx, non-402 HTTP response.
type HTTPError struct {
	StatusCode int
	Body       string
}

func (e *HTTPError) Error() string { return fmt.Sprintf("tenzro: http %d: %s", e.StatusCode, e.Body) }
