package tenzro_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"

	tenzro "github.com/tenzro/tenzro-sdk-go"
)

const zeroAddr = "0x0000000000000000000000000000000000000001"

// live returns a client for the dev node named by TENZRO_RPC_URL, or skips.
func live(t *testing.T) *tenzro.Client {
	url := os.Getenv("TENZRO_RPC_URL")
	if url == "" {
		t.Skip("TENZRO_RPC_URL not set; skipping live-node test")
	}
	return tenzro.NewClient(url, tenzro.DefaultChainID)
}

func ctx(t *testing.T) context.Context {
	c, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	t.Cleanup(cancel)
	return c
}

func TestLiveChainID(t *testing.T) {
	c := live(t)
	id, err := c.GetChainId(ctx(t))
	if err != nil {
		t.Fatal(err)
	}
	if id != 13380 {
		t.Fatalf("chain id = %d, want 13380", id)
	}
}

func TestLiveReads(t *testing.T) {
	c := live(t)
	h, err := c.GetBlockNumber(ctx(t))
	if err != nil || h == 0 {
		t.Fatalf("block number %d err %v", h, err)
	}
	bal, err := c.GetBalance(ctx(t), zeroAddr)
	if err != nil || bal.Sign() < 0 {
		t.Fatalf("balance %v err %v", bal, err)
	}
	if _, err := c.GetNonce(ctx(t), zeroAddr); err != nil {
		t.Fatal(err)
	}
	if _, err := c.PeerCount(ctx(t)); err != nil {
		t.Fatal(err)
	}
	st, err := c.GetStatus(ctx(t))
	if err != nil {
		t.Fatal(err)
	}
	if st.State == "" || st.MachineDID == "" {
		t.Fatalf("unexpected status %+v", st)
	}
	t.Logf("status: state=%s height=%d did=%s", st.State, st.BlockHeight, st.MachineDID)
}

func TestLiveRPCErrorIsTyped(t *testing.T) {
	c := live(t)
	_, err := c.ResolveDidDocument(ctx(t), "did:tenzro:machine:doesnotexist")
	var re *tenzro.RPCError
	if !errors.As(err, &re) {
		t.Fatalf("want *RPCError, got %T %v", err, err)
	}
	t.Logf("rpc error: %v", re)
}

func TestPaymentRequiredIsTyped(t *testing.T) {
	var n int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&n, 1)
		w.WriteHeader(402)
		w.Write([]byte("pay up"))
	}))
	defer srv.Close()
	c := tenzro.NewClient(srv.URL, 13380)
	_, err := c.GetChainId(ctx(t))
	if !tenzro.IsPaymentRequired(err) {
		t.Fatalf("want payment required, got %v", err)
	}
	if n != 1 {
		t.Fatalf("402 must not be retried, attempts=%d", n)
	}
}

func TestRetriesTransient(t *testing.T) {
	var n int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&n, 1) < 3 {
			w.WriteHeader(503)
			return
		}
		w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":"0x3444"}`))
	}))
	defer srv.Close()
	c := tenzro.NewClient(srv.URL, 13380, tenzro.WithRetries(3, time.Millisecond))
	id, err := c.GetChainId(ctx(t))
	if err != nil || id != 13380 || n != 3 {
		t.Fatalf("id=%d err=%v attempts=%d", id, err, n)
	}
}
