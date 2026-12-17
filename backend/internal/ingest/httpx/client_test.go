package httpx

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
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

func Test304SemCorpoEmDiscoRefazGET(t *testing.T) {
	const etag = `"abc"`
	for _, nome := range []string{"ausente", "vazio"} {
		t.Run(nome, func(t *testing.T) {
			var condicionais int
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("If-None-Match") == etag {
					condicionais++
					w.WriteHeader(http.StatusNotModified)
					return
				}
				w.Header().Set("ETag", etag)
				_, _ = w.Write([]byte("preco"))
			}))
			defer srv.Close()
			c := &Client{MinInterval: 0, Timeout: 2 * time.Second, StateDir: t.TempDir()}
			path := c.cachePath("b3", "preco")
			if err := os.MkdirAll(pathDir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path+".etag", []byte(etag), 0o644); err != nil {
				t.Fatal(err)
			}
			if nome == "vazio" {
				if err := os.WriteFile(path, nil, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			res, err := c.Get(context.Background(), Request{
				URL: srv.URL, Fonte: "b3", Chave: "preco", Cache: true, MaxBytes: 1024,
			})
			if err != nil || string(res.Body) != "preco" || res.NotModified || condicionais != 1 {
				t.Fatalf("err=%v notModified=%v condicionais=%d body=%q", err, res.NotModified, condicionais, res.Body)
			}
		})
	}
}

func Test304DentroDoTetoDevolveCorpo(t *testing.T) {
	const etag = `"grande"`
	corpo := bytes.Repeat([]byte("a"), 64)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", etag)
		_, _ = w.Write(corpo)
	}))
	defer srv.Close()
	c := &Client{MinInterval: 0, Timeout: 2 * time.Second, StateDir: t.TempDir()}
	// Teto do Tesouro, acima do antigo limite fixo de 32 MB.
	req := Request{URL: srv.URL, Fonte: "tesouro", Chave: "precos.csv", Cache: true, MaxBytes: 40 << 20}
	first, err := c.Get(context.Background(), req)
	if err != nil || !bytes.Equal(first.Body, corpo) {
		t.Fatal(err)
	}
	second, err := c.Get(context.Background(), req)
	if err != nil || !second.NotModified || !bytes.Equal(second.Body, corpo) {
		t.Fatalf("err=%v notModified=%v len=%d", err, second.NotModified, len(second.Body))
	}
}

func Test304AcimaDoTetoFalha(t *testing.T) {
	const etag = `"teto"`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotModified)
	}))
	defer srv.Close()
	c := &Client{MinInterval: 0, Timeout: 2 * time.Second, StateDir: t.TempDir()}
	path := c.cachePath("tesouro", "precos.csv")
	if err := os.MkdirAll(pathDir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path+".etag", []byte(etag), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, bytes.Repeat([]byte("b"), 64), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := c.Get(context.Background(), Request{
		URL: srv.URL, Fonte: "tesouro", Chave: "precos.csv", Cache: true, MaxBytes: 32,
	})
	var perm *PermanentError
	if !errors.As(err, &perm) {
		t.Fatal(err)
	}
}

func TestCorpoAcimaDoTetoFalha(t *testing.T) {
	var n int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		_, _ = w.Write(bytes.Repeat([]byte("x"), 50))
	}))
	defer srv.Close()
	c := &Client{MinInterval: 0, Timeout: 2 * time.Second, Backoff: []time.Duration{time.Second, time.Second, time.Second}}
	_, err := c.Get(context.Background(), Request{URL: srv.URL, MaxBytes: 10})
	var perm *PermanentError
	if n != 1 || !errors.As(err, &perm) {
		t.Fatalf("n=%d err=%v", n, err)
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

func pathDir(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' {
			return path[:i]
		}
	}
	return "."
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
