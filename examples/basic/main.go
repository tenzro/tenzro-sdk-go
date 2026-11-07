package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	tenzro "github.com/tenzro/tenzro-sdk-go"
)

func main() {
	endpoint := os.Getenv("TENZRO_RPC_URL")
	if endpoint == "" {
		endpoint = tenzro.DefaultEndpoint
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	c := tenzro.NewClient(endpoint, tenzro.DefaultChainID)
	id, err := c.GetChainId(ctx)
	if err != nil {
		log.Fatal(err)
	}
	bal, err := c.GetBalance(ctx, "0x0000000000000000000000000000000000000001")
	if err != nil {
		log.Fatal(err)
	}
	st, err := c.GetStatus(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("chain id: %d\nbalance: %s\nstate: %s height: %d\n", id, bal, st.State, st.BlockHeight)
}
