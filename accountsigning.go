package tenzro

import (
	"context"
	"crypto/mldsa"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
)

// The signature format Tenzro accounts sign with: ML-DSA-65 over the message
// representative M' = Prefix || Label || len(ctx) || ctx || SHA-512(M), where ctx
// names the protocol the signature is for, so a signature made for one context
// does not verify under another. Label is also the FIPS 204 context string the
// signature is made under. An account's address derives from its ML-DSA-65 key.
const (
	// SignatureLabel is the label of the ML-DSA-65 scheme and its FIPS 204 context string.
	SignatureLabel = "TENZRO-MLDSA65-SHA512"
	// PublicKeySize is the size of an ML-DSA-65 verifying key.
	PublicKeySize = 1952
	// SignatureSize is the size of an ML-DSA-65 signature.
	SignatureSize = 3309
	// TransactionContext is the signing context of a ledger transaction; the message is its hash.
	TransactionContext = "tenzro/tx"

	signaturePrefix = "TenzroSignature2026"
	accountDomain   = "tenzro/account"
)

// MessageRepresentative returns M' of message under context.
func MessageRepresentative(context string, message []byte) ([]byte, error) {
	if len(context) > 255 {
		return nil, errors.New("tenzro: a context is at most 255 bytes")
	}
	ph := sha512.Sum512(message)
	m := make([]byte, 0, len(signaturePrefix)+len(SignatureLabel)+1+len(context)+len(ph))
	m = append(m, signaturePrefix...)
	m = append(m, SignatureLabel...)
	m = append(m, byte(len(context)))
	m = append(m, context...)
	m = append(m, ph[:]...)
	return m, nil
}

// AccountAddress returns the 20-byte account address of an ML-DSA-65 key, 0x-prefixed hex:
// SHA-256("tenzro/account" || 0x03 || key)[..20].
func AccountAddress(publicKey []byte) (string, error) {
	if len(publicKey) != PublicKeySize {
		return "", fmt.Errorf("tenzro: an ML-DSA-65 key is %d bytes", PublicKeySize)
	}
	pre := make([]byte, 0, len(accountDomain)+1+PublicKeySize)
	pre = append(pre, accountDomain...)
	pre = append(pre, 0x03)
	pre = append(pre, publicKey...)
	h := sha256.Sum256(pre)
	return "0x" + hex.EncodeToString(h[:20]), nil
}

// VerifySignature reports whether signature is publicKey's ML-DSA-65 signature of message under context.
func VerifySignature(publicKey []byte, context string, message, signature []byte) bool {
	if len(publicKey) != PublicKeySize || len(signature) != SignatureSize {
		return false
	}
	m, err := MessageRepresentative(context, message)
	if err != nil {
		return false
	}
	pk, err := mldsa.NewPublicKey(mldsa.MLDSA65(), publicKey)
	if err != nil {
		return false
	}
	return mldsa.Verify(pk, m, signature, &mldsa.Options{Context: SignatureLabel}) == nil
}

// AccountKey is an account key made from a 32-byte seed. A passkey's PRF output or a
// hardware key only unlocks the seed; the ML-DSA-65 key signs for the account.
type AccountKey struct{ sk *mldsa.PrivateKey }

// NewAccountKey makes the account key of a 32-byte seed.
func NewAccountKey(seed []byte) (*AccountKey, error) {
	sk, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), seed)
	if err != nil {
		return nil, err
	}
	return &AccountKey{sk: sk}, nil
}

// PublicKey returns the 1952-byte verifying key.
func (k *AccountKey) PublicKey() []byte { return k.sk.PublicKey().Bytes() }

// Address returns the account address.
func (k *AccountKey) Address() string {
	a, _ := AccountAddress(k.PublicKey())
	return a
}

// Sign signs message under context.
func (k *AccountKey) Sign(context string, message []byte) ([]byte, error) {
	m, err := MessageRepresentative(context, message)
	if err != nil {
		return nil, err
	}
	return k.sk.SignDeterministic(m, &mldsa.Options{Context: SignatureLabel})
}

// Transaction is a native ledger transfer. From and To are 32-byte addresses (hex, no prefix needed).
type Transaction struct {
	ChainID    uint64
	From, To   [32]byte
	Nonce      uint64
	GasLimit   uint64
	GasPrice   uint64
	Timestamp  int64 // milliseconds
	ValidUntil int64 // milliseconds
	Amount     *big.Int
	Memo       string
}

func (t *Transaction) txTypeJSON() string {
	if t.Amount.IsUint64() {
		return fmt.Sprintf(`{"Transfer":{"amount":%s}}`, t.Amount.String())
	}
	return fmt.Sprintf(`{"Transfer":{"amount":"%s"}}`, t.Amount.String())
}

// Hash returns the transaction hash: SHA-256 over the little-endian fields, the type JSON and the memo.
func (t *Transaction) Hash() [32]byte {
	b := make([]byte, 0, 256)
	u := func(v uint64) { b = binary.LittleEndian.AppendUint64(b, v) }
	u(t.ChainID)
	b = append(b, t.From[:]...)
	b = append(b, t.To[:]...)
	u(t.Nonce)
	u(t.GasLimit)
	u(t.GasPrice)
	u(uint64(t.Timestamp))
	u(uint64(t.ValidUntil))
	b = append(b, t.txTypeJSON()...)
	b = append(b, t.Memo...)
	return sha256.Sum256(b)
}

// SignedRequest returns the tenzro_sendRawTransaction JSON-RPC request body carrying the
// transaction, the signer's public key and the ML-DSA-65 signature of the transaction hash.
func (t *Transaction) SignedRequest(id uint64, publicKey, signature []byte) ([]byte, error) {
	type params struct {
		From       string          `json:"from"`
		To         string          `json:"to"`
		Value      string          `json:"value"`
		GasLimit   uint64          `json:"gas_limit"`
		GasPrice   uint64          `json:"gas_price"`
		Nonce      uint64          `json:"nonce"`
		ChainID    uint64          `json:"chain_id"`
		Timestamp  int64           `json:"timestamp"`
		ValidUntil int64           `json:"valid_until"`
		TxType     json.RawMessage `json:"tx_type"`
		PublicKey  string          `json:"public_key"`
		Signature  struct {
			MlDsa string `json:"ml_dsa"`
		} `json:"signature"`
	}
	p := params{
		From: "0x" + hex.EncodeToString(t.From[:]), To: "0x" + hex.EncodeToString(t.To[:]),
		Value: t.Amount.String(), GasLimit: t.GasLimit, GasPrice: t.GasPrice, Nonce: t.Nonce,
		ChainID: t.ChainID, Timestamp: t.Timestamp, ValidUntil: t.ValidUntil,
		TxType: json.RawMessage(t.txTypeJSON()), PublicKey: hex.EncodeToString(publicKey),
	}
	p.Signature.MlDsa = hex.EncodeToString(signature)
	return json.Marshal(struct {
		JSONRPC string `json:"jsonrpc"`
		ID      uint64 `json:"id"`
		Method  string `json:"method"`
		Params  params `json:"params"`
	}{"2.0", id, "tenzro_sendRawTransaction", p})
}

// SignTransaction signs t with key and returns the request body.
func (k *AccountKey) SignTransaction(t *Transaction, id uint64) ([]byte, error) {
	h := t.Hash()
	sig, err := k.Sign(TransactionContext, h[:])
	if err != nil {
		return nil, err
	}
	return t.SignedRequest(id, k.PublicKey(), sig)
}

// SendTransaction signs t with key and submits it with tenzro_sendRawTransaction; it returns the transaction hash.
func (c *Client) SendTransaction(ctx context.Context, key *AccountKey, t *Transaction) (string, error) {
	body, err := key.SignTransaction(t, 1)
	if err != nil {
		return "", err
	}
	var env struct {
		Params json.RawMessage `json:"params"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return "", err
	}
	var hash string
	err = c.Call(ctx, "tenzro_sendRawTransaction", env.Params, &hash)
	return hash, err
}
