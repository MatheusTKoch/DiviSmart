package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"divismart/backend/internal/config"
	"divismart/backend/internal/db"
	"divismart/backend/internal/dbsetup"
	"divismart/backend/internal/httpapi"
	"divismart/backend/internal/scrape"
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
		return fmt.Errorf("uso: divismart api|dbsetup|scrape [--mode=diario|frequente]|seed")
	}
	cfg := config.Load()
	ctx := context.Background()
	switch args[0] {
	case "api":
		pool, err := db.Open(ctx, cfg)
		if err != nil {
			return err
		}
		defer pool.Close()
		return httpapi.New(cfg, pool).ListenAndServe()
	case "dbsetup":
		return dbsetup.Run(ctx, cfg)
	case "scrape":
		mode := "all"
		for _, arg := range args[1:] {
			if value, ok := strings.CutPrefix(arg, "--mode="); ok {
				mode = value
			}
		}
		return scrape.Run(ctx, cfg, mode)
	case "seed":
		return seed.Run(ctx, cfg)
	default:
		return fmt.Errorf("comando desconhecido: %s", args[0])
	}
}
