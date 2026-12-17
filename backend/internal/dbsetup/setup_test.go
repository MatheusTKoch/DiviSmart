package dbsetup

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"divismart/backend/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestReconcileComLock(t *testing.T) {
	if os.Getenv("DIVISMART_CONTRACT_TEST") != "1" {
		t.Skip("defina DIVISMART_CONTRACT_TEST=1 para exercitar o contrato contra Postgres")
	}
	cfg := config.Load()
	cfg.StateDir = t.TempDir()
	if err := os.WriteFile(filepath.Join(cfg.StateDir, ".database_initialized.lock"), []byte("previo"), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := Run(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	if err := Run(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, cfg.AppDSN())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	rows, err := pool.Query(ctx, `
		SELECT table_name, column_name
		FROM information_schema.columns
		WHERE table_schema = 'public'
		  AND (
		    column_name IN ('datapregao', 'taxacompra', 'disponivel', 'segmento_atuacao')
		    OR table_name = 'fii_informe'
		  )`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	found := map[string]bool{}
	for rows.Next() {
		var table, col string
		if err := rows.Scan(&table, &col); err != nil {
			t.Fatal(err)
		}
		found[col] = true
		if table == "fii_informe" {
			found["fii_informe"] = true
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	for _, need := range []string{"datapregao", "taxacompra", "disponivel", "segmento_atuacao", "fii_informe"} {
		if !found[need] {
			t.Fatalf("information_schema sem %s (%v)", need, found)
		}
	}
}
