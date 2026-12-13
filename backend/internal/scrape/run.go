package scrape

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"divismart/backend/internal/config"
	"divismart/backend/internal/db"
	"golang.org/x/sync/errgroup"
)

// Run executes the same scraper groups as run-scrapers.js.
// diario and the full run skip when today's UTC lock already exists.
// frequente has no lock. A failure in notícias aborts the batch before the lock is written.
func Run(ctx context.Context, cfg config.Config, mode string) error {
	if mode == "" {
		mode = "all"
	}
	hoje := time.Now().UTC().Format("2006-01-02")
	var lock string
	switch mode {
	case "diario":
		lock = lockPath(cfg, ".scraper_daily_last_run.lock")
		log.Printf("=== Iniciando Scrapers Diários (Modo: %s) ===", mode)
	case "frequente":
		log.Printf("=== Iniciando Scrapers Frequentes (Modo: %s) ===", mode)
	default:
		lock = lockPath(cfg, ".scraper_last_run.lock")
		log.Println("=== Iniciando TODOS os Scrapers (Modo: Geral) ===")
	}
	if lock != "" {
		if raw, err := os.ReadFile(lock); err == nil && strings.TrimSpace(string(raw)) == hoje {
			log.Printf("=== Scrapers já executados hoje (%s). Pulando execução... ===", hoje)
			return nil
		}
	}

	pool, err := db.Open(ctx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()

	type job func() error
	var jobs []job
	add := func(fn job) { jobs = append(jobs, fn) }
	if mode != "frequente" {
		add(func() error { return jobNoticias(ctx, pool) })
		add(func() error { return jobAcoes(ctx, pool, cfg) })
		add(func() error { return jobTesouro(ctx, pool) })
		add(func() error { return jobFii(ctx, pool, cfg) })
		add(func() error { return jobDividendosAcoes(ctx, pool, cfg) })
		add(func() error { return jobDividendosFii(ctx, pool, cfg) })
	}
	if mode != "diario" {
		add(func() error { return jobIndicadores(ctx, pool) })
	}
	add(func() error { return jobCotacoes(ctx, pool) })

	group, _ := errgroup.WithContext(ctx)
	for _, fn := range jobs {
		fn := fn
		group.Go(fn)
	}
	if err := group.Wait(); err != nil {
		return fmt.Errorf("FALHA NA EXECUÇÃO DOS SCRAPERS: %w", err)
	}
	if lock != "" {
		if err := os.WriteFile(lock, []byte(hoje), 0o644); err != nil {
			return err
		}
	}
	log.Printf("=== Fluxo de scraping [%s] finalizado com sucesso para %s! ===", mode, hoje)
	return nil
}

func lockPath(cfg config.Config, name string) string {
	dir := cfg.StateDir
	if dir == "" {
		dir = "."
	} else if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Printf("não foi possível criar %s: %v", dir, err)
	}
	return filepath.Join(dir, name)
}
