package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"divismart/backend/internal/auth"
	"divismart/backend/internal/config"
	"divismart/backend/internal/db"
	"divismart/backend/internal/dbsetup"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

func TestDividendosAgendaRequiresAuth(t *testing.T) {
	srv := New(config.Config{SessionSecret: "contract-secret-32-bytes-minimum"}, nil)
	req := httptest.NewRequest(http.MethodPost, "/dividendos_agenda", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status %d body %q", rec.Code, rec.Body.String())
	}
}

func TestDividendosOwnership(t *testing.T) {
	pool, cfg := openDividendosTestDB(t)
	ctx := context.Background()
	ownerID := insertUser(t, pool, fmt.Sprintf("own%d@ex.com", time.Now().UnixNano()%1_000_000_000))
	otherID := insertUser(t, pool, fmt.Sprintf("oth%d@ex.com", time.Now().UnixNano()%1_000_000_000))
	ownerCart := insertCarteira(t, pool, ownerID, "Dono")
	otherCart := insertCarteira(t, pool, otherID, "Outro")
	acaoID := insertAcao(t, pool, "PETR4", "Petrobras")
	insertPosicaoAcao(t, pool, ownerCart, acaoID, 100)
	insertPosicaoAcao(t, pool, otherCart, acaoID, 50)
	insertDividendoAcao(t, pool, acaoID, "2026-12-23", "1.21", "Dividendo", "pago")

	ts := httptest.NewServer(New(cfg, pool).Handler())
	t.Cleanup(ts.Close)

	ownerToken := tokenFor(t, cfg.SessionSecret, ownerID)
	otherToken := tokenFor(t, cfg.SessionSecret, otherID)
	bodyOwner := fmt.Sprintf(`{"cID":%d,"dataInicial":"2026-12-01","dataFinal":"2026-12-31"}`, ownerCart)
	bodyOtherOnOwner := bodyOwner

	ownLoad := postRaw(t, ts.URL+"/dividendos_load", bodyOwner, ownerToken)
	if ownLoad.StatusCode != http.StatusOK {
		t.Fatalf("load dono %d %s", ownLoad.StatusCode, ownLoad.Body)
	}
	var loaded struct {
		Acao []map[string]any `json:"acao"`
	}
	if err := json.Unmarshal(ownLoad.Body, &loaded); err != nil {
		t.Fatal(err)
	}
	if len(loaded.Acao) != 1 || loaded.Acao[0]["Ticker"] != "PETR4" {
		t.Fatalf("load dono %#v", loaded)
	}
	if loaded.Acao[0]["TipoProvento"] != "Dividendo" || loaded.Acao[0]["Status"] != "pago" {
		t.Fatalf("campos novos %#v", loaded.Acao[0])
	}

	stolenLoad := postRaw(t, ts.URL+"/dividendos_load", bodyOtherOnOwner, otherToken)
	if stolenLoad.StatusCode != http.StatusOK {
		t.Fatalf("load alheio %d %s", stolenLoad.StatusCode, stolenLoad.Body)
	}
	var stolen struct {
		Acao    []any `json:"acao"`
		Fii     []any `json:"fii"`
		Tesouro []any `json:"tesouro"`
	}
	if err := json.Unmarshal(stolenLoad.Body, &stolen); err != nil {
		t.Fatal(err)
	}
	if len(stolen.Acao)+len(stolen.Fii)+len(stolen.Tesouro) != 0 {
		t.Fatalf("load vazou %#v", stolen)
	}

	ownChart := postRaw(t, ts.URL+"/chart_dividendos", bodyOwner, ownerToken)
	if ownChart.StatusCode != http.StatusOK {
		t.Fatalf("chart dono %d %s", ownChart.StatusCode, ownChart.Body)
	}
	var chart []map[string]any
	if err := json.Unmarshal(ownChart.Body, &chart); err != nil {
		t.Fatal(err)
	}
	if len(chart) == 0 {
		t.Fatal("chart do dono vazio")
	}

	stolenChart := postRaw(t, ts.URL+"/chart_dividendos", bodyOtherOnOwner, otherToken)
	if stolenChart.StatusCode != http.StatusOK {
		t.Fatalf("chart alheio %d %s", stolenChart.StatusCode, stolenChart.Body)
	}
	var stolenChartRows []any
	if err := json.Unmarshal(stolenChart.Body, &stolenChartRows); err != nil {
		t.Fatal(err)
	}
	if len(stolenChartRows) != 0 {
		t.Fatalf("chart vazou %#v", stolenChartRows)
	}

	ownAgenda := postRaw(t, ts.URL+"/dividendos_agenda", bodyOwner, ownerToken)
	if ownAgenda.StatusCode != http.StatusOK {
		t.Fatalf("agenda dono %d %s", ownAgenda.StatusCode, ownAgenda.Body)
	}
	var agenda []map[string]any
	if err := json.Unmarshal(ownAgenda.Body, &agenda); err != nil {
		t.Fatal(err)
	}
	if len(agenda) != 1 || agenda[0]["ticker"] != "PETR4" || agenda[0]["tipoProvento"] != "Dividendo" {
		t.Fatalf("agenda %#v", agenda)
	}
	if _, ok := agenda[0]["valorTotal"].(string); !ok {
		t.Fatalf("valorTotal deve ser string %#v", agenda[0]["valorTotal"])
	}

	stolenAgenda := postRaw(t, ts.URL+"/dividendos_agenda", bodyOtherOnOwner, otherToken)
	if stolenAgenda.StatusCode != http.StatusOK {
		t.Fatalf("agenda alheia %d %s", stolenAgenda.StatusCode, stolenAgenda.Body)
	}
	var stolenAgendaRows []any
	if err := json.Unmarshal(stolenAgenda.Body, &stolenAgendaRows); err != nil {
		t.Fatal(err)
	}
	if len(stolenAgendaRows) != 0 {
		t.Fatalf("agenda vazou %#v", stolenAgendaRows)
	}

	_ = ctx
}

func TestDividendosUniquenessTipos(t *testing.T) {
	pool, _ := openDividendosTestDB(t)
	acaoID := insertAcao(t, pool, fmt.Sprintf("UQ%04d", time.Now().UnixNano()%10000), "Uniq")
	insertDividendoAcao(t, pool, acaoID, "2026-12-23", "1.21", "Dividendo", "pago")
	insertDividendoAcao(t, pool, acaoID, "2026-12-23", "0.40", "JCP", "pago")
	var n int
	if err := pool.QueryRow(context.Background(),
		`SELECT count(*) FROM dividendos_acoes WHERE acaoid = $1 AND datapagamento::date = '2026-12-23'`, acaoID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("dois tipos na mesma data: %d", n)
	}
	_, err := pool.Exec(context.Background(), `
		INSERT INTO dividendos_acoes (datapagamento, valorpagamento, acaoid, tipoprovento, status)
		VALUES ('2026-12-23', 1.21, $1, 'Dividendo', 'pago')`, acaoID)
	if err == nil {
		t.Fatal("unicidade ativo+datapagamento+tipoprovento deveria recusar duplicata")
	}
}

func openDividendosTestDB(t *testing.T) (*pgxpool.Pool, config.Config) {
	t.Helper()
	if os.Getenv("DIVISMART_CONTRACT_TEST") != "1" {
		t.Skip("defina DIVISMART_CONTRACT_TEST=1 para exercitar posse contra Postgres")
	}
	cfg := config.Load()
	if cfg.SessionSecret == "" {
		cfg.SessionSecret = "contract-secret-32-bytes-minimum"
	}
	cfg.StateDir = t.TempDir()
	ctx := context.Background()
	if err := dbsetup.Run(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	pool, err := db.Open(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool, cfg
}

func insertUser(t *testing.T, pool *pgxpool.Pool, email string) int {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("segredo"), 4)
	if err != nil {
		t.Fatal(err)
	}
	var id int
	err = pool.QueryRow(context.Background(),
		`INSERT INTO users (email, nome, sobrenome, password) VALUES ($1, 'T', 'T', $2) RETURNING userid`,
		email, string(hash)).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func insertCarteira(t *testing.T, pool *pgxpool.Pool, userID int, nome string) int {
	t.Helper()
	var id int
	err := pool.QueryRow(context.Background(),
		`INSERT INTO carteiras (nome, userid) VALUES ($1, $2) RETURNING carteiraid`, nome, userID).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func insertAcao(t *testing.T, pool *pgxpool.Pool, ticker, nome string) int {
	t.Helper()
	var id int
	err := pool.QueryRow(context.Background(), `
		INSERT INTO acoes (ticker, descricao) VALUES ($1, $2)
		ON CONFLICT (ticker) DO UPDATE SET descricao = EXCLUDED.descricao
		RETURNING acaoid`, ticker, nome).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func insertPosicaoAcao(t *testing.T, pool *pgxpool.Pool, carteiraID, acaoID, qtd int) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `
		INSERT INTO ativos_acoes (quantidade, valorinvestido, datacadastro, carteiraid, acaoid)
		VALUES ($1, 10, NOW(), $2, $3)`, qtd, carteiraID, acaoID)
	if err != nil {
		t.Fatal(err)
	}
}

func insertDividendoAcao(t *testing.T, pool *pgxpool.Pool, acaoID int, dia, valor, tipo, status string) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `
		INSERT INTO dividendos_acoes (datapagamento, valorpagamento, acaoid, datacom, tipoprovento, status)
		VALUES ($1, $2, $3, $1, $4, $5)
		ON CONFLICT (acaoid, datapagamento, tipoprovento) DO UPDATE SET valorpagamento = EXCLUDED.valorpagamento`,
		dia, valor, acaoID, tipo, status)
	if err != nil {
		t.Fatal(err)
	}
}

func tokenFor(t *testing.T, secret string, userID int) string {
	t.Helper()
	tok, err := auth.Create(secret, userID, false, true, nil, time.Now(), auth.MaxAge)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}
