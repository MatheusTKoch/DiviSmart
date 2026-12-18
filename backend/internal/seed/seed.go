package seed

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"strings"

	"divismart/backend/internal/config"
	"divismart/backend/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/crypto/bcrypt"
)

func Run(ctx context.Context, cfg config.Config) error {
	if cfg.PostgresDB == "" || cfg.PostgresUser == "" || cfg.PostgresPassword == "" {
		return fmt.Errorf("Variáveis ausentes no .env: POSTGRES_DB, POSTGRES_USER, POSTGRES_PASSWORD. Copie .env.example e preencha o banco antes de rodar o seed.")
	}
	pool, err := db.Open(ctx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()

	catalogo, err := carregarCatalogo(ctx, conn.Conn())
	if err != nil {
		return err
	}
	if faltando := CatalogoInsuficiente(catalogo); len(faltando) > 0 {
		return fmt.Errorf("O banco ainda não tem %s. Rode `divismart ingest --mode=daily` e o backfill antes do seed.", strings.Join(faltando, ", "))
	}
	tx, err := conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	email := strings.ToLower(strings.TrimSpace(cfg.DemoUserEmail))
	userID, err := garantirUsuario(ctx, tx, email)
	if err != nil {
		return err
	}
	for _, perfil := range PerfisDemo {
		carteira, err := MontarCarteira(perfil, catalogo, CapitalDemo)
		if err != nil {
			return err
		}
		carteiraID, err := garantirCarteira(ctx, tx, userID, carteira.Nome)
		if err != nil {
			return err
		}
		if err := substituirPosicoes(ctx, tx, carteiraID, carteira); err != nil {
			return err
		}
		log.Printf("%s pronta", carteira.Nome)
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	log.Println("Demonstração pronta. Entre por /demo. Rodar de novo substitui as posições dessas três carteiras.")
	return nil
}

func carregarCatalogo(ctx context.Context, conn *pgx.Conn) (Catalogo, error) {
	var catalogo Catalogo
	rows, err := conn.Query(ctx, `SELECT acaoid, ticker, precoatual, dividendyield, beta FROM acoes ORDER BY ticker`)
	if err != nil {
		return catalogo, err
	}
	for rows.Next() {
		var item Acao
		var preco, dy, beta pgtype.Numeric
		if err := rows.Scan(&item.AcaoID, &item.Ticker, &preco, &dy, &beta); err != nil {
			rows.Close()
			return catalogo, err
		}
		item.PrecoAtual = numericPtr(preco)
		item.DividendYield = numericPtr(dy)
		item.Beta = numericPtr(beta)
		catalogo.Acoes = append(catalogo.Acoes, item)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return catalogo, err
	}

	rows, err = conn.Query(ctx, `SELECT fundoimobiliarioid, ticker, precoatual, dividendyield FROM fundo_imobiliario ORDER BY ticker`)
	if err != nil {
		return catalogo, err
	}
	for rows.Next() {
		var item Fii
		var preco, dy pgtype.Numeric
		if err := rows.Scan(&item.FundoImobiliarioID, &item.Ticker, &preco, &dy); err != nil {
			rows.Close()
			return catalogo, err
		}
		item.PrecoAtual = numericPtr(preco)
		item.DividendYield = numericPtr(dy)
		catalogo.Fiis = append(catalogo.Fiis, item)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return catalogo, err
	}

	rows, err = conn.Query(ctx, `SELECT tesouroid, descricao, investimentominimo, vencimento FROM tesouro_direto ORDER BY descricao`)
	if err != nil {
		return catalogo, err
	}
	defer rows.Close()
	for rows.Next() {
		var item Tesouro
		var minimo pgtype.Numeric
		var vencimento pgtype.Date
		if err := rows.Scan(&item.TesouroID, &item.Descricao, &minimo, &vencimento); err != nil {
			return catalogo, err
		}
		item.InvestimentoMinimo = numericPtr(minimo)
		if vencimento.Valid {
			item.Vencimento = vencimento.Time.UTC().Format("2006-01-02")
		}
		catalogo.Tesouros = append(catalogo.Tesouros, item)
	}
	return catalogo, rows.Err()
}

func garantirUsuario(ctx context.Context, tx pgx.Tx, email string) (int, error) {
	rows, err := tx.Query(ctx, `SELECT userid FROM users WHERE lower(email) = $1 ORDER BY userid ASC`, email)
	if err != nil {
		return 0, err
	}
	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if len(ids) > 1 {
		log.Printf("Há %d usuários com o e-mail %s. A demonstração usa o de menor id.", len(ids), email)
	}
	if len(ids) > 0 {
		if _, err := tx.Exec(ctx, `UPDATE users SET is_demo = TRUE, can_logout = FALSE WHERE userid = $1`, ids[0]); err != nil {
			return 0, err
		}
		log.Printf("Usuário demo já existia (id %d). Marcado como demonstração, sem logout.", ids[0])
		return ids[0], nil
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return 0, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(hex.EncodeToString(raw)), 10)
	if err != nil {
		return 0, err
	}
	var id int
	err = tx.QueryRow(ctx, `
		INSERT INTO users (email, nome, sobrenome, password, is_demo, can_logout)
		VALUES ($1, $2, $3, $4, TRUE, FALSE)
		RETURNING userid`, email, "Demonstração", "DiviSmart", string(hash)).Scan(&id)
	if err != nil {
		return 0, err
	}
	log.Printf("Usuário demo criado (id %d, %s). O acesso é pelo botão de demonstração, sem senha.", id, email)
	return id, nil
}

func garantirCarteira(ctx context.Context, tx pgx.Tx, userID int, nome string) (int, error) {
	var id int
	err := tx.QueryRow(ctx, `
		SELECT carteiraid FROM carteiras
		WHERE userid = $1 AND nome = $2 AND deletedat IS NULL
		ORDER BY carteiraid ASC LIMIT 1`, userID, nome).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != pgx.ErrNoRows {
		return 0, err
	}
	err = tx.QueryRow(ctx, `INSERT INTO carteiras (nome, userid) VALUES ($1, $2) RETURNING carteiraid`, nome, userID).Scan(&id)
	return id, err
}

func substituirPosicoes(ctx context.Context, tx pgx.Tx, carteiraID int, carteira Carteira) error {
	for _, stmt := range []string{
		`UPDATE ativos_acoes SET deletedat = NOW() WHERE carteiraid = $1 AND deletedat IS NULL`,
		`UPDATE ativos_fii SET deletedat = NOW() WHERE carteiraid = $1 AND deletedat IS NULL`,
		`UPDATE ativos_tesouro SET deletedat = NOW() WHERE carteiraid = $1 AND deletedat IS NULL`,
	} {
		if _, err := tx.Exec(ctx, stmt, carteiraID); err != nil {
			return err
		}
	}
	for _, item := range carteira.Acoes {
		if _, err := tx.Exec(ctx, `
			INSERT INTO ativos_acoes (quantidade, valorinvestido, datacadastro, carteiraid, acaoid)
			VALUES ($1, $2, date_trunc('year', NOW()), $3, $4)`,
			int(item.Quantidade), item.ValorInvestido, carteiraID, item.ID); err != nil {
			return err
		}
	}
	for _, item := range carteira.Fii {
		if _, err := tx.Exec(ctx, `
			INSERT INTO ativos_fii (quantidade, valorinvestido, datacadastro, carteiraid, fiid)
			VALUES ($1, $2, date_trunc('year', NOW()), $3, $4)`,
			int(item.Quantidade), item.ValorInvestido, carteiraID, item.ID); err != nil {
			return err
		}
	}
	for _, item := range carteira.Tesouro {
		if _, err := tx.Exec(ctx, `
			INSERT INTO ativos_tesouro (quantidade, valorinvestido, datacadastro, carteiraid, tesouroid)
			VALUES ($1, $2, date_trunc('year', NOW()), $3, $4)`,
			item.Quantidade, item.ValorInvestido, carteiraID, item.ID); err != nil {
			return err
		}
	}
	return nil
}

func numericPtr(n pgtype.Numeric) *float64 {
	if !n.Valid {
		return nil
	}
	f, err := n.Float64Value()
	if err != nil || !f.Valid {
		return nil
	}
	return &f.Float64
}
