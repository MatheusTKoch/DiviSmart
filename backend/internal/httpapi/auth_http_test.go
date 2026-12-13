package httpapi

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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
