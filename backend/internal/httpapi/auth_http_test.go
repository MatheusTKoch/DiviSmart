package httpapi

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"divismart/backend/internal/config"
)

func TestUnauthorizedLogoutAndCORS(t *testing.T) {
	srv := New(config.Config{
		SessionSecret:  "contract-secret",
		AllowedOrigins: []string{"http://localhost:5173"},
	}, nil)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/profile_load", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized || string(body) != "Usuário não autenticado" {
		t.Fatalf("status %d body %q", res.StatusCode, body)
	}
	if res.Header.Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Fatalf("cors %q", res.Header.Get("Access-Control-Allow-Origin"))
	}

	logout, err := http.Post(ts.URL+"/logout", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(logout.Body)
	logout.Body.Close()
	if logout.StatusCode != http.StatusOK || string(raw) != "sucesso" {
		t.Fatalf("logout %d %q", logout.StatusCode, raw)
	}
}

func TestHealth(t *testing.T) {
	srv := New(config.Config{}, nil)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != "ok" {
		t.Fatalf("status %d body %q", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("content-type %q", ct)
	}
}

func TestSessionSecretMinimum(t *testing.T) {
	if err := ValidateSessionSecret("ci-secret"); err == nil {
		t.Fatal("ci-secret tem 9 bytes e deve ser recusado")
	}
	if err := ValidateSessionSecret(strings.Repeat("a", 31)); err == nil {
		t.Fatal("31 bytes")
	}
	if err := ValidateSessionSecret(strings.Repeat("b", 32)); err != nil {
		t.Fatal(err)
	}
}

func TestListenAndServeRejectsShortSecret(t *testing.T) {
	srv := New(config.Config{SessionSecret: "ci-secret", Port: "0"}, nil)
	done := make(chan error, 1)
	go func() { done <- srv.ListenAndServe() }()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "SESSION_SECRET") {
			t.Fatalf("err %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("ListenAndServe não recusou SESSION_SECRET curto")
	}
}
