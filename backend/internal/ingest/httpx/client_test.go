package httpx

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestSegundaChamadaEsperaIntervalo(t *testing.T) {
	var mu sync.Mutex
	var starts []time.Time
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		starts = append(starts, time.Now())
		mu.Unlock()
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()
	c := &Client{MinInterval: 150 * time.Millisecond, Timeout: 2 * time.Second}
	ctx := context.Background()
	if _, err := c.Get(ctx, Request{URL: srv.URL}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Get(ctx, Request{URL: srv.URL}); err != nil {
		t.Fatal(err)
	}
	if len(starts) != 2 || starts[1].Sub(starts[0]) < 150*time.Millisecond {
		t.Fatalf("starts %v", starts)
	}
}

func Test429SucedeNaSegundaTentativa(t *testing.T) {
	var n int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		if n == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()
	c := &Client{
		MinInterval: 0,
		Timeout:     2 * time.Second,
		Backoff:     []time.Duration{40 * time.Millisecond, 40 * time.Millisecond, 40 * time.Millisecond},
	}
	start := time.Now()
	res, err := c.Get(context.Background(), Request{URL: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 || string(res.Body) != "ok" || time.Since(start) < 40*time.Millisecond {
		t.Fatalf("n=%d body=%q elapsed=%s", n, res.Body, time.Since(start))
	}
}

func Test304ReusaCorpoEmCache(t *testing.T) {
	var n int
	const etag = `"abc"`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", etag)
		_, _ = w.Write([]byte("preco"))
	}))
	defer srv.Close()
	c := &Client{MinInterval: 0, Timeout: 2 * time.Second, StateDir: t.TempDir()}
	ctx := context.Background()
	req := Request{URL: srv.URL, Fonte: "b3", Chave: "preco", Cache: true, MaxBytes: 1024}
	first, err := c.Get(ctx, req)
	if err != nil || string(first.Body) != "preco" {
		t.Fatalf("%v %q", err, first.Body)
	}
	second, err := c.Get(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	if !second.NotModified || string(second.Body) != "preco" || n != 2 {
		t.Fatalf("n=%d %+v", n, second)
	}
}

func Test400DaB3NaoERetentado(t *testing.T) {
	var n int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()
	c := &Client{
		MinInterval: 0,
		Timeout:     2 * time.Second,
		Backoff:     []time.Duration{time.Second, time.Second, time.Second},
	}
	_, err := c.Get(context.Background(), Request{URL: srv.URL + "/api/download/requestname?fileName=TradeInformationConsolidated"})
	var st *StatusError
	if n != 1 || err == nil || !asStatus(err, &st) || st.Code != http.StatusBadRequest {
		t.Fatalf("n=%d err=%v", n, err)
	}
}

func asStatus(err error, dest **StatusError) bool {
	if err == nil {
		return false
	}
	e, ok := err.(*StatusError)
	if !ok {
		return false
	}
	*dest = e
	return true
}
