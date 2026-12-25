package dbsetup

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"divismart/backend/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Run creates the database when missing and applies the idempotent schema.
// The lock file is written on the first successful pass. Later starts still
// reconcile every statement so new columns land on databases that already exist.
func Run(ctx context.Context, cfg config.Config) error {
	dir := cfg.StateDir
	if dir == "" {
		dir = "."
	}
	if cfg.StateDir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	lock := filepath.Join(dir, ".database_initialized.lock")
	_, statErr := os.Stat(lock)
	existed := statErr == nil
	if existed {
		log.Println("Reconciliando schema.")
	} else if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
		return statErr
	} else {
		log.Println("=== Inicializando Banco de Dados (Primeira Execução) ===")
	}

	if err := ensureDatabase(ctx, cfg); err != nil {
		return err
	}
	pool, err := pgxpool.New(ctx, cfg.AppDSN())
	if err != nil {
		return err
	}
	defer pool.Close()
	for _, stmt := range schemaStatements {
		if _, err := pool.Exec(ctx, stmt); err != nil {
			return fmt.Errorf("schema: %w", err)
		}
	}
	if !existed {
		body := "Banco criado em: " + time.Now().UTC().Format(time.RFC3339Nano)
		if err := os.WriteFile(lock, []byte(body), 0o644); err != nil {
			return err
		}
		log.Println("Tabelas criadas com sucesso.")
		log.Println("=== Fluxo de setup de banco de dados finalizado! ===")
	}
	return nil
}

func ensureDatabase(ctx context.Context, cfg config.Config) error {
	pool, err := pgxpool.New(ctx, cfg.AdminDSN())
	if err != nil {
		return err
	}
	defer pool.Close()
	name := cfg.PostgresDB
	if name == "" {
		name = "divismart"
	}
	if !safeIdent(name) {
		return fmt.Errorf("POSTGRES_DB inválido")
	}
	var exists int
	if err := pool.QueryRow(ctx, "SELECT 1 FROM pg_database WHERE datname = $1", name).Scan(&exists); err != nil {
		if err.Error() == "no rows in result set" {
			exists = 0
		} else {
			return err
		}
	}
	if exists == 0 {
		if _, err := pool.Exec(ctx, `CREATE DATABASE "`+name+`"`); err != nil {
			return err
		}
		log.Printf("Banco de dados %q criado com sucesso!", name)
	}
	if cfg.AppUser != "" && cfg.AppPassword != "" {
		if !safeIdent(cfg.AppUser) {
			return fmt.Errorf("APP_USER inválido")
		}
		var role int
		err := pool.QueryRow(ctx, "SELECT 1 FROM pg_roles WHERE rolname = $1", cfg.AppUser).Scan(&role)
		if err != nil && err.Error() != "no rows in result set" {
			return err
		}
		if role == 0 {
			pass := strings.ReplaceAll(cfg.AppPassword, "'", "''")
			if _, err := pool.Exec(ctx, fmt.Sprintf(`CREATE USER "%s" WITH PASSWORD '%s'`, cfg.AppUser, pass)); err != nil {
				return err
			}
			if _, err := pool.Exec(ctx, fmt.Sprintf(`GRANT ALL PRIVILEGES ON DATABASE "%s" TO "%s"`, name, cfg.AppUser)); err != nil {
				return err
			}
			log.Printf("Usuário %q criado com sucesso!", cfg.AppUser)
		}
	}
	return nil
}

func safeIdent(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '_' {
			return false
		}
	}
	return true
}

var schemaStatements = []string{
	`CREATE TABLE IF NOT EXISTS noticias (
		noticiaid SERIAL PRIMARY KEY,
		titulo VARCHAR(255) NOT NULL,
		resumo TEXT,
		fonte VARCHAR(50) NOT NULL,
		link TEXT NOT NULL UNIQUE,
		dataatualizacao TIMESTAMP WITHOUT TIME ZONE DEFAULT CURRENT_TIMESTAMP
	)`,
	`CREATE TABLE IF NOT EXISTS users (
		userid SERIAL PRIMARY KEY,
		email VARCHAR(50) NOT NULL,
		nome VARCHAR(50) NOT NULL,
		sobrenome VARCHAR(100) NOT NULL,
		password VARCHAR(100) NOT NULL
	)`,
	`ALTER TABLE users ADD COLUMN IF NOT EXISTS is_demo BOOLEAN NOT NULL DEFAULT FALSE`,
	`ALTER TABLE users ADD COLUMN IF NOT EXISTS can_logout BOOLEAN NOT NULL DEFAULT TRUE`,
	`CREATE TABLE IF NOT EXISTS password_resets (
		"userId" INT NOT NULL PRIMARY KEY,
		token_hash VARCHAR(255) NOT NULL,
		expires_at TIMESTAMP WITHOUT TIME ZONE NOT NULL,
		created_at TIMESTAMP WITHOUT TIME ZONE DEFAULT NOW(),
		FOREIGN KEY ("userId") REFERENCES users(userid) ON DELETE CASCADE
	)`,
	`CREATE TABLE IF NOT EXISTS carteiras (
		carteiraid SERIAL PRIMARY KEY,
		nome TEXT NOT NULL,
		userid INT NOT NULL,
		deletedat TIMESTAMP WITHOUT TIME ZONE,
		FOREIGN KEY (userid) REFERENCES users("userid")
	)`,
	`CREATE TABLE IF NOT EXISTS cotacoes (
		cotacaoid SERIAL PRIMARY KEY,
		ativo TEXT NOT NULL UNIQUE,
		valoratual NUMERIC(15, 2) NOT NULL,
		dataatualizacao TIMESTAMP WITHOUT TIME ZONE NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS acoes (
		acaoid SERIAL PRIMARY KEY,
		ticker VARCHAR(6) NOT NULL UNIQUE,
		descricao TEXT NOT NULL,
		precoatual NUMERIC(15, 2),
		pl NUMERIC(10, 2),
		pvp NUMERIC(10, 2),
		dividendyield NUMERIC(6, 2),
		beta NUMERIC(10, 4),
		dataatualizacao TIMESTAMP WITHOUT TIME ZONE
	)`,
	`ALTER TABLE acoes ADD COLUMN IF NOT EXISTS beta NUMERIC(10, 4)`,
	`ALTER TABLE acoes ALTER COLUMN beta TYPE NUMERIC(10, 4)`,
	`CREATE TABLE IF NOT EXISTS ativos_acoes (
		ativoacaoid SERIAL PRIMARY KEY,
		quantidade INT NOT NULL,
		valorinvestido NUMERIC(15, 2),
		datacadastro TIMESTAMP WITHOUT TIME ZONE NOT NULL,
		carteiraid INT NOT NULL,
		deletedat TIMESTAMP WITHOUT TIME ZONE,
		acaoid INT NOT NULL,
		FOREIGN KEY(carteiraid) REFERENCES carteiras("carteiraid"),
		FOREIGN KEY (acaoid) REFERENCES acoes("acaoid")
	)`,
	`CREATE TABLE IF NOT EXISTS dividendos_acoes (
		dividendoacaoid SERIAL PRIMARY KEY,
		datapagamento TIMESTAMP WITHOUT TIME ZONE NOT NULL,
		valorpagamento NUMERIC(15, 2),
		acaoid INT NOT NULL,
		datacom DATE,
		tipoprovento VARCHAR(30),
		status VARCHAR(20),
		FOREIGN KEY (acaoid) REFERENCES acoes("acaoid"),
		UNIQUE(acaoid, datapagamento, tipoprovento)
	)`,
	`CREATE TABLE IF NOT EXISTS fundo_imobiliario (
		fundoimobiliarioid SERIAL PRIMARY KEY,
		ticker VARCHAR(7) NOT NULL UNIQUE,
		segmento TEXT NOT NULL,
		precoatual NUMERIC(15, 2),
		pvp NUMERIC(10, 2),
		dividendyield NUMERIC(6, 2),
		dataatualizacao TIMESTAMP WITHOUT TIME ZONE
	)`,
	`CREATE TABLE IF NOT EXISTS ativos_fii (
		ativofiid SERIAL PRIMARY KEY,
		quantidade INT NOT NULL,
		valorinvestido NUMERIC(15, 2),
		datacadastro TIMESTAMP WITHOUT TIME ZONE NOT NULL,
		carteiraid INT NOT NULL,
		deletedat TIMESTAMP WITHOUT TIME ZONE,
		fiid INT NOT NULL,
		FOREIGN KEY(carteiraid) REFERENCES carteiras("carteiraid"),
		FOREIGN KEY (fiid) REFERENCES fundo_imobiliario("fundoimobiliarioid")
	)`,
	`CREATE TABLE IF NOT EXISTS dividendos_fii (
		dividendofiid SERIAL PRIMARY KEY,
		datapagamento TIMESTAMP WITHOUT TIME ZONE NOT NULL,
		valorpagamento NUMERIC(15, 2),
		fiid INT NOT NULL,
		datacom DATE,
		tipoprovento VARCHAR(30),
		status VARCHAR(20),
		FOREIGN KEY (fiid) REFERENCES fundo_imobiliario("fundoimobiliarioid"),
		UNIQUE(fiid, datapagamento, tipoprovento)
	)`,
	`CREATE TABLE IF NOT EXISTS tesouro_direto (
		tesouroid SERIAL PRIMARY KEY,
		descricao TEXT NOT NULL UNIQUE,
		investimentominimo NUMERIC(15, 2) NOT NULL,
		vencimento DATE NOT NULL,
		codigotitulo VARCHAR(20)
	)`,
	`CREATE TABLE IF NOT EXISTS ativos_tesouro (
		ativotesouroid SERIAL PRIMARY KEY,
		quantidade NUMERIC(15, 3) NOT NULL,
		valorinvestido NUMERIC(15, 2),
		datacadastro TIMESTAMP WITHOUT TIME ZONE NOT NULL,
		carteiraid INT NOT NULL,
		deletedat TIMESTAMP WITHOUT TIME ZONE,
		tesouroid INT NOT NULL,
		FOREIGN KEY(carteiraid) REFERENCES carteiras("carteiraid"),
		FOREIGN KEY (tesouroid) REFERENCES tesouro_direto("tesouroid")
	)`,
	`ALTER TABLE ativos_tesouro ALTER COLUMN quantidade TYPE NUMERIC(15, 3) USING quantidade::NUMERIC(15, 3)`,
	`ALTER TABLE acoes ADD COLUMN IF NOT EXISTS datapregao DATE`,
	`ALTER TABLE acoes ADD COLUMN IF NOT EXISTS isin VARCHAR(12)`,
	`ALTER TABLE fundo_imobiliario ADD COLUMN IF NOT EXISTS datapregao DATE`,
	`ALTER TABLE fundo_imobiliario ADD COLUMN IF NOT EXISTS datacompetencia DATE`,
	`ALTER TABLE fundo_imobiliario ADD COLUMN IF NOT EXISTS isin VARCHAR(12)`,
	`ALTER TABLE fundo_imobiliario ADD COLUMN IF NOT EXISTS segmento_atuacao TEXT`,
	`ALTER TABLE fundo_imobiliario ADD COLUMN IF NOT EXISTS valor_patrimonial NUMERIC(18, 8)`,
	`ALTER TABLE tesouro_direto ADD COLUMN IF NOT EXISTS taxacompra NUMERIC(12, 4)`,
	`ALTER TABLE tesouro_direto ADD COLUMN IF NOT EXISTS data_base DATE`,
	`ALTER TABLE tesouro_direto ADD COLUMN IF NOT EXISTS disponivel BOOLEAN NOT NULL DEFAULT TRUE`,
	`ALTER TABLE tesouro_direto ADD COLUMN IF NOT EXISTS indexador VARCHAR(20)`,
	`CREATE TABLE IF NOT EXISTS precos_fechamento (
		ticker VARCHAR(12) NOT NULL,
		data DATE NOT NULL,
		fechamento NUMERIC(18, 6) NOT NULL,
		PRIMARY KEY (ticker, data)
	)`,
	`CREATE TABLE IF NOT EXISTS indices_fechamento (
		simbolo VARCHAR(16) NOT NULL,
		data DATE NOT NULL,
		fechamento NUMERIC(18, 4) NOT NULL,
		PRIMARY KEY (simbolo, data)
	)`,
	`CREATE TABLE IF NOT EXISTS fii_informe (
		isin VARCHAR(12) NOT NULL,
		competencia DATE NOT NULL,
		cnpj VARCHAR(20),
		nome TEXT,
		segmento_atuacao TEXT,
		valor_patrimonial NUMERIC(18, 8),
		yield_mes NUMERIC(18, 8),
		PRIMARY KEY (isin, competencia)
	)`,
	`CREATE TABLE IF NOT EXISTS ingest_state (
		fonte TEXT PRIMARY KEY,
		cursor DATE,
		etag TEXT,
		updated_at TIMESTAMP WITHOUT TIME ZONE NOT NULL DEFAULT NOW()
	)`,
	`CREATE TABLE IF NOT EXISTS dividendos_tesouro (
		dividendotesouroid SERIAL PRIMARY KEY,
		datapagamento TIMESTAMP WITHOUT TIME ZONE NOT NULL,
		valorpagamento NUMERIC(15, 2),
		tesouroid INT NOT NULL,
		datacom DATE,
		tipoprovento VARCHAR(30),
		status VARCHAR(20),
		FOREIGN KEY (tesouroid) REFERENCES tesouro_direto("tesouroid"),
		UNIQUE(tesouroid, datapagamento, tipoprovento)
	)`,
	`ALTER TABLE dividendos_acoes ADD COLUMN IF NOT EXISTS datacom DATE`,
	`ALTER TABLE dividendos_acoes ADD COLUMN IF NOT EXISTS tipoprovento VARCHAR(30)`,
	`ALTER TABLE dividendos_acoes ADD COLUMN IF NOT EXISTS status VARCHAR(20)`,
	`ALTER TABLE dividendos_fii ADD COLUMN IF NOT EXISTS datacom DATE`,
	`ALTER TABLE dividendos_fii ADD COLUMN IF NOT EXISTS tipoprovento VARCHAR(30)`,
	`ALTER TABLE dividendos_fii ADD COLUMN IF NOT EXISTS status VARCHAR(20)`,
	`ALTER TABLE dividendos_tesouro ADD COLUMN IF NOT EXISTS datacom DATE`,
	`ALTER TABLE dividendos_tesouro ADD COLUMN IF NOT EXISTS tipoprovento VARCHAR(30)`,
	`ALTER TABLE dividendos_tesouro ADD COLUMN IF NOT EXISTS status VARCHAR(20)`,
	`ALTER TABLE dividendos_acoes DROP CONSTRAINT IF EXISTS dividendos_acoes_acaoid_datapagamento_key`,
	`ALTER TABLE dividendos_fii DROP CONSTRAINT IF EXISTS dividendos_fii_fiid_datapagamento_key`,
	`ALTER TABLE dividendos_tesouro DROP CONSTRAINT IF EXISTS dividendos_tesouro_tesouroid_datapagamento_key`,
	`DROP INDEX IF EXISTS dividendos_acoes_acaoid_datapagamento_key`,
	`DROP INDEX IF EXISTS dividendos_fii_fiid_datapagamento_key`,
	`DROP INDEX IF EXISTS dividendos_tesouro_tesouroid_datapagamento_key`,
	`CREATE UNIQUE INDEX IF NOT EXISTS dividendos_acoes_acaoid_datapagamento_tipoprovento_key
		ON dividendos_acoes (acaoid, datapagamento, tipoprovento)`,
	`CREATE UNIQUE INDEX IF NOT EXISTS dividendos_fii_fiid_datapagamento_tipoprovento_key
		ON dividendos_fii (fiid, datapagamento, tipoprovento)`,
	`CREATE UNIQUE INDEX IF NOT EXISTS dividendos_tesouro_tesouroid_datapagamento_tipoprovento_key
		ON dividendos_tesouro (tesouroid, datapagamento, tipoprovento)`,
}
