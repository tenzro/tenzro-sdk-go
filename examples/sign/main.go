// Command sign makes an account key from a seed, reads its nonce from the network,
// and signs a transfer without sending it. Set TENZRO_RPC_URL to use another endpoint.
package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"log"
	"math/big"
	"os"
	"time"

	tenzro "github.com/tenzro/tenzro-sdk-go"
)

func main() {
	url := os.Getenv("TENZRO_RPC_URL")
	if url == "" {
		url = "https://rpc.tenzro.xyz"
	}
	ctx := context.Background()
	c := tenzro.NewClient(url, tenzro.DefaultChainID)

	key, err := tenzro.NewAccountKey(bytes.Repeat([]byte{1}, 32)) // use a real 32-byte secret seed
	if err != nil {
		log.Fatal(err)
	}
	nonce, err := c.GetNonce(ctx, key.Address())
	if err != nil {
		log.Fatal(err)
	}
	tx := &tenzro.Transaction{
		ChainID: tenzro.DefaultChainID, Nonce: nonce, GasLimit: 21000, GasPrice: 1_000_000_000,
		Timestamp: time.Now().UnixMilli(), ValidUntil: time.Now().Add(5 * time.Minute).UnixMilli(),
		Amount: big.NewInt(1),
	}
	copy(tx.From[:], mustHex(key.Address()))
	copy(tx.To[:], bytes.Repeat([]byte{2}, 32))
	body, err := key.SignTransaction(tx, 1)
	if err != nil {
		log.Fatal(err)
	}
	h := tx.Hash()
	fmt.Printf("account %s nonce %d\nhash 0x%x\nrequest %d bytes\n", key.Address(), nonce, h, len(body))
	// c.SendTransaction(ctx, key, tx) submits it.
}

func mustHex(a string) []byte {
	b, err := hex.DecodeString(a[2:])
	if err != nil {
		log.Fatal(err)
	}
	return b
}
