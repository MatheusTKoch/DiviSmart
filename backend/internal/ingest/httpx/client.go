package httpx

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"divismart/backend/internal/config"
)

const OfficialUA = "DiviSmart/1.0 (gestao de carteira; +https://github.com/MatheusTKoch/DiviSmart)"

// Request descreve uma ida à rede. Chave vazia não grava cache.
type Request struct {
	URL       string
	Fonte     string
	Chave     string
	MaxBytes  int64
	Timeout   time.Duration
	UserAgent string
	Cache     bool
	// Stream grava o corpo só em disco. Usado no ZIP anual.
	Stream bool
}

// Result é o corpo baixado ou reaproveitado do disco.
type Result struct {
	Body         []byte
	Path         string
	Status       int
	NotModified  bool
	ETag         string
	LastModified string
}

// StatusError é uma resposta HTTP concluída.
type StatusError struct {
	Code int
	URL  string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("http %d", e.Code)
}

// PermanentError não é retentado (teto de corpo, URL inválida).
type PermanentError struct {
	Err error
}

func (e *PermanentError) Error() string { return e.Err.Error() }
func (e *PermanentError) Unwrap() error { return e.Err }

// Client serializa a rede: uma requisição por vez e um intervalo mínimo
// entre o início de duas idas. Leitura de disco não espera.
type Client struct {
	MinInterval time.Duration
	Timeout     time.Duration
	StateDir    string
	UserAgent   string
	Backoff     []time.Duration
	HTTP        *http.Client

	sleep func(time.Duration)
	now   func() time.Time

	queue     sync.Mutex
	mu        sync.Mutex
	lastStart time.Time
}

func New(cfg config.Config) *Client {
	dir := cfg.StateDir
	if dir == "" {
		dir = "."
	}
	return &Client{
		MinInterval: cfg.IngestMinInterval,
		Timeout:     cfg.IngestHTTPTimeout,
		StateDir:    dir,
		UserAgent:   OfficialUA,
		Backoff:     []time.Duration{2 * time.Second, 8 * time.Second, 32 * time.Second},
		HTTP:        http.DefaultClient,
	}
}

func (c *Client) clock() time.Time {
	if c.now != nil {
		return c.now()
	}
	return time.Now()
}

func (c *Client) pause(d time.Duration) {
	if d <= 0 {
		return
	}
	if c.sleep != nil {
		c.sleep(d)
		return
	}
	time.Sleep(d)
}

func (c *Client) backoff(i int) time.Duration {
	b := c.Backoff
	if len(b) == 0 {
		b = []time.Duration{2 * time.Second, 8 * time.Second, 32 * time.Second}
	}
	if i < 0 {
		i = 0
	}
	if i >= len(b) {
		return b[len(b)-1]
	}
	return b[i]
}

func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return http.DefaultClient
}

// Get faz no máximo três tentativas. Timeout, erro de conexão, 429, 500,
// 502, 503 e 504 esperam 2s e depois 8s (a escala segue 2s, 8s, 32s), além
// do intervalo mínimo. HTTP 400 e 404 não são retentados.
func (c *Client) Get(ctx context.Context, req Request) (Result, error) {
	if strings.TrimSpace(req.URL) == "" {
		return Result{}, &PermanentError{Err: fmt.Errorf("url vazia")}
	}
	c.queue.Lock()
	defer c.queue.Unlock()
	var last error
	conditional := true
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			if err := c.sleepCtx(ctx, c.backoff(attempt-1)); err != nil {
				return Result{}, err
			}
		}
		res, err := c.once(ctx, req, conditional)
		if err == nil {
			return res, nil
		}
		if errors.Is(err, errRefresh) {
			conditional = false
			res, err = c.once(ctx, req, false)
			if err == nil {
				return res, nil
			}
		}
		last = err
		if ctx.Err() != nil {
			return Result{}, ctx.Err()
		}
		if !retryable(err) {
			return Result{}, err
		}
	}
	return Result{}, last
}

var errRefresh = errors.New("cache 304 sem corpo")

func retryable(err error) bool {
	if err == nil {
		return false
	}
	var perm *PermanentError
	if errors.As(err, &perm) {
		return false
	}
	var st *StatusError
	if errors.As(err, &st) {
		switch st.Code {
		case http.StatusTooManyRequests, http.StatusInternalServerError,
			http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
			return true
		default:
			return false
		}
	}
	if errors.Is(err, context.Canceled) {
		return false
	}
	var ne net.Error
	if errors.As(err, &ne) {
		return true
	}
	return errors.Is(err, context.DeadlineExceeded) || errors.Is(err, io.ErrUnexpectedEOF)
}

func (c *Client) sleepCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	if c.sleep != nil {
		c.sleep(d)
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (c *Client) once(ctx context.Context, req Request, conditional bool) (Result, error) {
	c.mu.Lock()
	if c.MinInterval > 0 && !c.lastStart.IsZero() {
		wait := c.MinInterval - c.clock().Sub(c.lastStart)
		if wait > 0 {
			c.mu.Unlock()
			if err := c.sleepCtx(ctx, wait); err != nil {
				return Result{}, err
			}
			c.mu.Lock()
		}
	}
	c.lastStart = c.clock()
	c.mu.Unlock()

	timeout := req.Timeout
	if timeout <= 0 {
		timeout = c.Timeout
	}
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodGet, req.URL, nil)
	if err != nil {
		return Result{}, &PermanentError{Err: err}
	}
	ua := req.UserAgent
	if ua == "" {
		ua = c.UserAgent
	}
	if ua == "" {
		ua = OfficialUA
	}
	httpReq.Header.Set("User-Agent", ua)

	var cachePath string
	if req.Cache && req.Chave != "" {
		cachePath = c.cachePath(req.Fonte, req.Chave)
		if conditional {
			if etag, err := os.ReadFile(cachePath + ".etag"); err == nil && len(etag) > 0 {
				httpReq.Header.Set("If-None-Match", string(etag))
			}
			if lm, err := os.ReadFile(cachePath + ".lastmod"); err == nil && len(lm) > 0 {
				httpReq.Header.Set("If-Modified-Since", string(lm))
			}
		}
	}

	res, err := c.httpClient().Do(httpReq)
	if err != nil {
		if ctx.Err() != nil {
			return Result{}, ctx.Err()
		}
		return Result{}, err
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNotModified {
		info, statErr := os.Stat(cachePath)
		if cachePath == "" || statErr != nil || info.Size() == 0 {
			return Result{}, errRefresh
		}
		max := bodyLimit(req.MaxBytes)
		if info.Size() > max {
			return Result{}, &PermanentError{Err: fmt.Errorf("corpo em cache acima do teto de %d bytes", max)}
		}
		out := Result{
			Path:         cachePath,
			Status:       res.StatusCode,
			NotModified:  true,
			ETag:         res.Header.Get("ETag"),
			LastModified: res.Header.Get("Last-Modified"),
		}
		if req.Stream {
			return out, nil
		}
		body, readErr := os.ReadFile(cachePath)
		if readErr != nil {
			return Result{}, errRefresh
		}
		out.Body = body
		return out, nil
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 1<<20))
		return Result{}, &StatusError{Code: res.StatusCode, URL: req.URL}
	}

	max := bodyLimit(req.MaxBytes)
	out := Result{
		Status:       res.StatusCode,
		ETag:         res.Header.Get("ETag"),
		LastModified: res.Header.Get("Last-Modified"),
	}
	if req.Stream && cachePath != "" {
		if err := streamCache(cachePath, res.Body, max, out.ETag, out.LastModified); err != nil {
			return Result{}, err
		}
		out.Path = cachePath
		return out, nil
	}
	body, err := readLimit(res.Body, max)
	if err != nil {
		return Result{}, err
	}
	out.Body = body
	if cachePath != "" {
		if err := writeCache(cachePath, body, out.ETag, out.LastModified); err != nil {
			return Result{}, &PermanentError{Err: err}
		}
		out.Path = cachePath
	}
	return out, nil
}

func streamCache(path string, r io.Reader, max int64, etag, lastMod string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return &PermanentError{Err: err}
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".part-*")
	if err != nil {
		return &PermanentError{Err: err}
	}
	tmpName := tmp.Name()
	n, cerr := io.Copy(tmp, &io.LimitedReader{R: r, N: max + 1})
	closeErr := tmp.Close()
	if cerr != nil || closeErr != nil {
		_ = os.Remove(tmpName)
		if cerr != nil {
			return cerr
		}
		return closeErr
	}
	if n > max {
		_ = os.Remove(tmpName)
		return &PermanentError{Err: fmt.Errorf("corpo acima do teto de %d bytes", max)}
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return &PermanentError{Err: err}
	}
	if err := writeSidecar(path+".etag", etag); err != nil {
		return &PermanentError{Err: err}
	}
	if err := writeSidecar(path+".lastmod", lastMod); err != nil {
		return &PermanentError{Err: err}
	}
	return nil
}

func bodyLimit(max int64) int64 {
	if max <= 0 {
		return 20 << 20
	}
	return max
}

func readLimit(r io.Reader, max int64) ([]byte, error) {
	lr := &io.LimitedReader{R: r, N: max + 1}
	body, err := io.ReadAll(lr)
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > max {
		return nil, &PermanentError{Err: fmt.Errorf("corpo acima do teto de %d bytes", max)}
	}
	return body, nil
}

func (c *Client) cachePath(fonte, chave string) string {
	dir := c.StateDir
	if dir == "" {
		dir = "."
	}
	return filepath.Join(dir, "cache", sanitize(fonte), sanitize(chave))
}

func sanitize(s string) string {
	s = strings.Map(func(r rune) rune {
		switch r {
		case '/', '\\', 0:
			return '_'
		default:
			return r
		}
	}, s)
	if s == "" || s == "." || s == ".." {
		return "_"
	}
	return s
}

func writeCache(path string, body []byte, etag, lastMod string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".part-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	_, werr := tmp.Write(body)
	cerr := tmp.Close()
	if werr != nil || cerr != nil {
		_ = os.Remove(tmpName)
		if werr != nil {
			return werr
		}
		return cerr
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := writeSidecar(path+".etag", etag); err != nil {
		return err
	}
	return writeSidecar(path+".lastmod", lastMod)
}

func writeSidecar(path, value string) error {
	if value == "" {
		_ = os.Remove(path)
		return nil
	}
	return os.WriteFile(path, []byte(value), 0o644)
}

// ReadCache devolve o corpo em disco sem ir à rede.
func (c *Client) ReadCache(fonte, chave string) ([]byte, bool) {
	if chave == "" {
		return nil, false
	}
	body, err := os.ReadFile(c.cachePath(fonte, chave))
	if err != nil {
		return nil, false
	}
	return body, true
}
