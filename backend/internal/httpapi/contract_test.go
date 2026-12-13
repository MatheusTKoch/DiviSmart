package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"divismart/backend/internal/config"
	"divismart/backend/internal/db"
	"divismart/backend/internal/dbsetup"
)

func TestContractRegisterCarteira(t *testing.T) {
	if os.Getenv("DIVISMART_CONTRACT_TEST") != "1" {
		t.Skip("defina DIVISMART_CONTRACT_TEST=1 para exercitar o contrato contra Postgres")
	}
	cfg := config.Load()
	cfg.StateDir = t.TempDir()
	if cfg.SessionSecret == "" {
		cfg.SessionSecret = "contract-secret"
	}
	ctx := context.Background()
	if err := dbsetup.Run(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	pool, err := db.Open(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	ts := httptest.NewServer(New(cfg, pool).Handler())
	t.Cleanup(ts.Close)

	email := fmt.Sprintf("c%d@ex.com", time.Now().UnixNano()%1_000_000_000)
	reg := postJSON(t, ts.URL+"/users_register", map[string]string{
		"email": email, "nome": "Ana", "sobrenome": "Teste", "senha": "segredo",
	}, "")
	if reg.StatusCode != http.StatusOK {
		t.Fatalf("register %d %s", reg.StatusCode, reg.Body)
	}
	var registered struct {
		Message string `json:"message"`
		Token   string `json:"token"`
	}
	if err := json.Unmarshal(reg.Body, &registered); err != nil || registered.Token == "" {
		t.Fatalf("register body %s", reg.Body)
	}
	if registered.Message != "Registro realizado com sucesso" {
		t.Fatalf("message %q", registered.Message)
	}

	noAuth := getRaw(t, ts.URL+"/profile_load", "")
	if noAuth.StatusCode != http.StatusUnauthorized || string(noAuth.Body) != "Usuário não autenticado" {
		t.Fatalf("sem token: %d %q", noAuth.StatusCode, noAuth.Body)
	}

	created := postRaw(t, ts.URL+"/carteira", `{"carteira":"Principal"}`, registered.Token)
	if created.StatusCode != http.StatusOK || string(created.Body) != "fecharModal" {
		t.Fatalf("carteira %d %q", created.StatusCode, created.Body)
	}

	loaded := postRaw(t, ts.URL+"/carteira_load", `{}`, registered.Token)
	if loaded.StatusCode != http.StatusOK {
		t.Fatalf("load %d %s", loaded.StatusCode, loaded.Body)
	}
	var carteiras []map[string]any
	if err := json.Unmarshal(loaded.Body, &carteiras); err != nil {
		t.Fatal(err)
	}
	if len(carteiras) != 1 || carteiras[0]["Nome"] != "Principal" || carteiras[0]["CarteiraID"] == nil {
		t.Fatalf("carteiras %#v", carteiras)
	}
}

type rawResponse struct {
	StatusCode int
	Body       []byte
}

func postJSON(t *testing.T, url string, payload any, token string) rawResponse {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	return postRaw(t, url, string(raw), token)
}

func postRaw(t *testing.T, url, body, token string) rawResponse {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	return rawResponse{StatusCode: res.StatusCode, Body: raw}
}

func getRaw(t *testing.T, url, token string) rawResponse {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	return rawResponse{StatusCode: res.StatusCode, Body: raw}
}
