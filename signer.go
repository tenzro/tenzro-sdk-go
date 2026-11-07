package tenzro

import "context"

// Signer is something that can sign a message or transaction digest on behalf
// of an account.
//
// This SDK deliberately ships NO implementation that holds a raw private key.
// Real signing happens through passkey, key-holder or TPM backends that live
// outside this module; inject one by implementing this interface. In v0 no
// Client method consumes a Signer yet: SendRawTransaction takes bytes that
// were already signed elsewhere.
type Signer interface {
	// Address returns the account address (0x-prefixed hex) the signer signs for.
	Address(ctx context.Context) (string, error)
	// Sign signs the given digest and returns the signature bytes.
	Sign(ctx context.Context, digest []byte) ([]byte, error)
}
