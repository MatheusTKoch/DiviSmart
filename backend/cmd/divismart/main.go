package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"divismart/backend/internal/config"
	"divismart/backend/internal/db"
	"divismart/backend/internal/dbsetup"
	"divismart/backend/internal/httpapi"
	"divismart/backend/internal/ingest"
	"divismart/backend/internal/seed"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("uso: divismart api|dbsetup|ingest [--mode=daily|backfill]|seed")
	}
	cfg := config.Load()
	ctx := context.Background()
	switch args[0] {
	case "api":
		if err := httpapi.ValidateSessionSecret(cfg.SessionSecret); err != nil {
			return err
		}
		pool, err := db.Open(ctx, cfg)
		if err != nil {
			return err
		}
		defer pool.Close()
		return httpapi.New(cfg, pool).ListenAndServe()
	case "dbsetup":
		return dbsetup.Run(ctx, cfg)
	case "ingest":
		return ingest.Run(ctx, cfg, flagMode(args[1:]))
	case "scrape":
		mode := flagMode(args[1:])
		if mode == "frequente" {
			log.Println("modo frequente removido; nenhuma requisição")
			return nil
		}
		log.Println("comando scrape aposentado; executando ingest --mode=daily")
		return ingest.Run(ctx, cfg, "daily")
	case "seed":
		return seed.Run(ctx, cfg)
	default:
		return fmt.Errorf("comando desconhecido: %s", args[0])
	}
}

func flagMode(args []string) string {
	mode := ""
	for _, arg := range args {
		if value, ok := strings.CutPrefix(arg, "--mode="); ok {
			mode = value
		}
	}
	return mode
}
