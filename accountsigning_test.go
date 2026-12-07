package tenzro

import (
	"bytes"
	"crypto/mldsa"
	"encoding/base64"
	"encoding/hex"
	"math/big"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func vectors(t *testing.T, kind string) [][]string {
	raw, err := os.ReadFile("fixtures/signing/composite.txt")
	if err != nil {
		t.Fatal(err)
	}
	var out [][]string
	for _, l := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(l, kind+"|") {
			out = append(out, strings.Split(l, "|")[1:])
		}
	}
	if len(out) == 0 {
		t.Fatalf("no %s vectors", kind)
	}
	return out
}

func unhex(t *testing.T, s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestRepresentativeMatchesEveryVector(t *testing.T) {
	for _, f := range vectors(t, "representative") {
		got, err := MessageRepresentative(f[0], unhex(t, f[1]))
		if err != nil || !bytes.Equal(got, unhex(t, f[2])) {
			t.Fatalf("representative mismatch for context %q", f[0])
		}
	}
}

func TestAccountAddressMatchesEveryVector(t *testing.T) {
	for _, f := range vectors(t, "account") {
		got, err := AccountAddress(unhex(t, f[0]))
		if err != nil || got != "0x"+f[1][:40] {
			t.Fatalf("address %s, want 0x%s", got, f[1][:40])
		}
	}
	if _, err := AccountAddress(make([]byte, 64)); err == nil {
		t.Fatal("a key that is not ML-DSA-65 named an account")
	}
}

func mustU64(t *testing.T, s string) uint64 {
	v, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func fromVector(t *testing.T, f []string) *Transaction { // f: chain..valid_until, amount_le
	tx := &Transaction{ChainID: mustU64(t, f[0]), Nonce: mustU64(t, f[3]), GasLimit: mustU64(t, f[4]), GasPrice: mustU64(t, f[5])}
	copy(tx.From[:], unhex(t, f[1]))
	copy(tx.To[:], unhex(t, f[2]))
	ts, _ := strconv.ParseInt(f[6], 10, 64)
	vu, _ := strconv.ParseInt(f[7], 10, 64)
	tx.Timestamp, tx.ValidUntil = ts, vu
	le := unhex(t, f[8])
	for i, j := 0, len(le)-1; i < j; i, j = i+1, j-1 {
		le[i], le[j] = le[j], le[i]
	}
	tx.Amount = new(big.Int).SetBytes(le)
	return tx
}

func TestTransactionHashMatchesEveryVector(t *testing.T) {
	for _, f := range vectors(t, "transaction") {
		tx := fromVector(t, f)
		tx.Memo = f[9]
		if tx.txTypeJSON() != f[10] {
			t.Fatalf("type json %s, want %s", tx.txTypeJSON(), f[10])
		}
		h := tx.Hash()
		if hex.EncodeToString(h[:]) != f[11] {
			t.Fatalf("hash %x, want %s", h, f[11])
		}
	}
}

func TestRequestBodyMatchesEveryVector(t *testing.T) {
	for _, f := range vectors(t, "request") {
		id := mustU64(t, f[0])
		tx := fromVector(t, f[1:10])
		got, err := tx.SignedRequest(id, unhex(t, f[10]), unhex(t, f[11]))
		if err != nil || string(got) != f[12] {
			t.Fatalf("request body differs from the vector:\n%s\n%s", got, f[12])
		}
	}
}

func TestSignAndVerifyAndContextBinding(t *testing.T) {
	seed := bytes.Repeat([]byte{7}, 32)
	k, err := NewAccountKey(seed)
	if err != nil {
		t.Fatal(err)
	}
	if len(k.PublicKey()) != PublicKeySize {
		t.Fatal("public key size")
	}
	msg := []byte("transfer 6 to bob")
	sig, err := k.Sign(TransactionContext, msg)
	if err != nil || len(sig) != SignatureSize {
		t.Fatalf("sign: %v len %d", err, len(sig))
	}
	if !VerifySignature(k.PublicKey(), TransactionContext, msg, sig) {
		t.Fatal("own signature does not verify")
	}
	if VerifySignature(k.PublicKey(), "tenzro/other", msg, sig) {
		t.Fatal("signature verified under another context")
	}
}

// An ML-DSA-65 signature made by another implementation (the Rust node tooling)
// verifies under its own context only.
func TestSignatureMadeElsewhereVerifiesUnderItsContextOnly(t *testing.T) {
	n := 0
	re := regexp.MustCompile(`"payload":"([^"]*)"`)
	sigRe := regexp.MustCompile(`"sig":"([0-9a-f]*)"`)
	for _, f := range vectors(t, "update") {
		if f[5] != "ok" {
			continue
		}
		key := unhex(t, f[0])
		payload, err := base64.StdEncoding.DecodeString(re.FindStringSubmatch(f[4])[1])
		if err != nil {
			t.Fatal(err)
		}
		msg := append([]byte("tenzro-update/3\ntargets\n"), payload...)
		found := false
		for _, m := range sigRe.FindAllStringSubmatch(f[4], -1) {
			sig := unhex(t, m[1])
			if len(sig) == SignatureSize && verifyUnder(key, "tenzro/update/ml-dsa", msg, sig) {
				found = true
				if verifyUnder(key, SignatureLabel, msg, sig) {
					t.Fatal("verified under the wrong context")
				}
			}
		}
		if !found {
			t.Fatal("no signature verified")
		}
		n++
	}
	if n == 0 {
		t.Fatal("no update vectors")
	}
}

func verifyUnder(key []byte, fipsContext string, msg, sig []byte) bool {
	pk, err := mldsa.NewPublicKey(mldsa.MLDSA65(), key)
	return err == nil && mldsa.Verify(pk, msg, sig, &mldsa.Options{Context: fipsContext}) == nil
}
