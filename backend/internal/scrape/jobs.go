package scrape

import (
	"context"
	_ "embed"
	"log"
	"strings"
	"time"

	"divismart/backend/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mmcdole/gofeed"
)

//go:embed rendimento-investir.csv
var tesouroCSV string

func jobNoticias(ctx context.Context, pool *pgxpool.Pool) error {
	log.Println("--- Iniciando Atualização Diária de Notícias ---")
	if _, err := pool.Exec(ctx, `DELETE FROM noticias WHERE dataatualizacao < CURRENT_DATE`); err != nil {
		return err
	}
	feeds := []struct{ fonte, url string }{
		{"InfoMoney", "https://www.infomoney.com.br/feed/"},
		{"G1 Economia", "https://g1.globo.com/rss/g1/economia/"},
	}
	parser := gofeed.NewParser()
	parser.UserAgent = userAgent
	for _, feed := range feeds {
		log.Printf("Buscando feed de: %s...", feed.fonte)
		parsed, err := parser.ParseURLWithContext(feed.url, ctx)
		if err != nil {
			return err
		}
		for _, item := range parsed.Items {
			resumo := item.Description
			if item.Content != "" && resumo == "" {
				resumo = item.Content
			}
			quando := time.Now()
			if item.PublishedParsed != nil {
				quando = *item.PublishedParsed
			}
			if _, err := pool.Exec(ctx, `
				INSERT INTO noticias (titulo, resumo, fonte, link, dataatualizacao)
				VALUES ($1, $2, $3, $4, $5)
				ON CONFLICT (link) DO NOTHING`,
				item.Title, resumo, feed.fonte, item.Link, quando); err != nil {
				return err
			}
		}
	}
	log.Println("--- Notícias do Dia Atualizadas com Sucesso ---")
	return nil
}

func jobAcoes(ctx context.Context, pool *pgxpool.Pool, cfg config.Config) error {
	if cfg.URLAcoes == "" {
		log.Println("URL_ACOES vazia; ações ignoradas.")
		return nil
	}
	html, err := fetchLatin1(ctx, cfg.URLAcoes, 15*time.Second)
	if err != nil {
		if err.Error() == "403" {
			log.Println("Erro 403: Acesso negado. Tente usar um User-Agent diferente ou um proxy.")
		} else {
			log.Printf("Erro na requisição do Fundamentus: %v", err)
		}
		return nil
	}
	dados, err := parseTabelaPares(html)
	if err != nil {
		log.Printf("Erro na requisição do Fundamentus: %v", err)
		return nil
	}
	log.Printf("Dados raspados: %d ações.", len(dados))
	for _, stock := range dados {
		log.Printf("Calculando Beta para %s...", stock.Ticker)
		beta := obterBeta(ctx, stock.Ticker, time.Now())
		if _, err := pool.Exec(ctx, `
			INSERT INTO acoes (ticker, descricao, beta)
			VALUES ($1, $2, $3)
			ON CONFLICT (ticker)
			DO UPDATE SET descricao = EXCLUDED.descricao, beta = EXCLUDED.beta`,
			stock.Ticker, stock.Descricao, beta); err != nil {
			log.Printf("Erro ao inserir dados no banco: %v", err)
			return nil
		}
		log.Printf("Salvo: %s", stock.Ticker)
	}
	return nil
}

func jobCotacoes(ctx context.Context, pool *pgxpool.Pool) error {
	ativos := []struct{ nome, ticker string }{
		{"Ouro/USD", "GC=F"},
		{"S&P 500", "^GSPC"},
		{"DowJones", "^DJI"},
	}
	log.Println("--- Iniciando atualização de cotações ---")
	for _, ativo := range ativos {
		preco, err := quotePreco(ctx, ativo.ticker)
		if err != nil {
			log.Printf("Erro ao buscar cotação do Yahoo para %s (%s): %v", ativo.nome, ativo.ticker, err)
			continue
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO cotacoes (ativo, valoratual, dataatualizacao)
			VALUES ($1, $2, $3)
			ON CONFLICT (ativo)
			DO UPDATE SET valoratual = EXCLUDED.valoratual, dataatualizacao = EXCLUDED.dataatualizacao`,
			ativo.nome, preco, time.Now()); err != nil {
			log.Printf("Erro ao fazer UPSERT para %s: %v", ativo.nome, err)
		}
	}
	return nil
}

func jobTesouro(ctx context.Context, pool *pgxpool.Pool) error {
	registros := parseTesouroCSV(tesouroCSV)
	log.Printf("Processando %d títulos da planilha...", len(registros))
	for _, item := range registros {
		if item.Vencimento == "" {
			continue
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO tesouro_direto (descricao, investimentominimo, vencimento, codigotitulo)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (descricao)
			DO UPDATE SET
				investimentominimo = EXCLUDED.investimentominimo,
				vencimento = EXCLUDED.vencimento,
				codigotitulo = COALESCE(EXCLUDED.codigotitulo, tesouro_direto.codigotitulo)`,
			item.Descricao, item.Minimo, item.Vencimento, item.Codigo); err != nil {
			log.Printf("Erro durante a importação: %v", err)
			return nil
		}
	}
	log.Println("Importação concluída com sucesso no PostgreSQL!")
	return nil
}

func jobFii(ctx context.Context, pool *pgxpool.Pool, cfg config.Config) error {
	if cfg.URLFii == "" {
		log.Println("URL_FII vazia; FIIs ignorados.")
		return nil
	}
	html, err := fetchLatin1(ctx, cfg.URLFii, 15*time.Second)
	if err != nil {
		log.Printf("Erro na requisicao: %v", err)
		return nil
	}
	dados, err := parseTabelaPares(html)
	if err != nil {
		log.Printf("Erro na requisicao: %v", err)
		return nil
	}
	log.Printf("Dados raspados: %d FIIs.", len(dados))
	for _, fii := range dados {
		if _, err := pool.Exec(ctx, `
			INSERT INTO fundo_imobiliario (ticker, segmento)
			VALUES ($1, $2)
			ON CONFLICT (ticker)
			DO UPDATE SET segmento = EXCLUDED.segmento`,
			fii.Ticker, fii.Descricao); err != nil {
			log.Printf("Erro ao inserir dados no banco: %v", err)
			return nil
		}
	}
	return nil
}

func jobDividendosAcoes(ctx context.Context, pool *pgxpool.Pool, cfg config.Config) error {
	if cfg.URLAcoesDividendos == "" {
		return nil
	}
	rows, err := pool.Query(ctx, `SELECT acaoid, ticker FROM acoes`)
	if err != nil {
		log.Printf("Erro fatal no processo principal: %v", err)
		return nil
	}
	type acao struct {
		id     int
		ticker string
	}
	var acoes []acao
	for rows.Next() {
		var item acao
		if err := rows.Scan(&item.id, &item.ticker); err != nil {
			rows.Close()
			return nil
		}
		acoes = append(acoes, item)
	}
	rows.Close()
	for _, acao := range acoes {
		lista := dividendosComRetry(ctx, cfg.URLAcoesDividendos+strings.ToUpper(acao.ticker), parseDividendosAcoes)
		if len(lista) > 0 {
			for _, item := range lista {
				if _, err := pool.Exec(ctx, `
					INSERT INTO dividendos_acoes (acaoid, datapagamento, valorpagamento)
					VALUES ($1, $2, $3)
					ON CONFLICT (acaoid, datapagamento)
					DO UPDATE SET valorpagamento = EXCLUDED.valorpagamento`,
					acao.id, item.Data, item.Valor); err != nil {
					log.Printf("Erro ao salvar dividendos de %s: %v", acao.ticker, err)
				}
			}
		}
		time.Sleep(3 * time.Second)
	}
	return nil
}

func jobDividendosFii(ctx context.Context, pool *pgxpool.Pool, cfg config.Config) error {
	if cfg.URLFiiDividendos == "" {
		return nil
	}
	rows, err := pool.Query(ctx, `SELECT fundoimobiliarioid, ticker FROM fundo_imobiliario`)
	if err != nil {
		log.Printf("Erro no processo: %v", err)
		return nil
	}
	type fundo struct {
		id     int
		ticker string
	}
	var fundos []fundo
	for rows.Next() {
		var item fundo
		if err := rows.Scan(&item.id, &item.ticker); err != nil {
			rows.Close()
			return nil
		}
		fundos = append(fundos, item)
	}
	rows.Close()
	for _, fundo := range fundos {
		html, err := fetchLatin1(ctx, cfg.URLFiiDividendos+strings.ToUpper(fundo.ticker), 15*time.Second)
		var lista []dividendo
		if err == nil {
			lista, _ = parseDividendosFii(html)
		}
		for _, item := range lista {
			_, _ = pool.Exec(ctx, `
				INSERT INTO dividendos_fii (fiid, datapagamento, valorpagamento)
				VALUES ($1, $2, $3)
				ON CONFLICT (fiid, datapagamento)
				DO UPDATE SET valorpagamento = EXCLUDED.valorpagamento`,
				fundo.id, item.Data, item.Valor)
		}
		time.Sleep(5 * time.Second)
	}
	return nil
}

func jobIndicadores(ctx context.Context, pool *pgxpool.Pool) error {
	if err := atualizarIndicadores(ctx, pool, `SELECT ticker FROM acoes ORDER BY ticker ASC`, `
		UPDATE acoes
		SET precoatual = $1, pl = $2, pvp = $3, dividendyield = $4, dataatualizacao = $5
		WHERE ticker = $6`, true); err != nil {
		log.Printf("Erro durante a execução do script: %v", err)
		return nil
	}
	if err := atualizarIndicadores(ctx, pool, `SELECT ticker FROM fundo_imobiliario ORDER BY ticker ASC`, `
		UPDATE fundo_imobiliario
		SET precoatual = $1, pvp = $2, dividendyield = $3, dataatualizacao = $4
		WHERE ticker = $5`, false); err != nil {
		log.Printf("Erro durante a execução do script: %v", err)
	}
	return nil
}

func atualizarIndicadores(ctx context.Context, pool *pgxpool.Pool, listSQL, updateSQL string, comPL bool) error {
	rows, err := pool.Query(ctx, listSQL)
	if err != nil {
		return err
	}
	var tickers []string
	for rows.Next() {
		var ticker string
		if err := rows.Scan(&ticker); err != nil {
			rows.Close()
			return err
		}
		tickers = append(tickers, ticker)
	}
	rows.Close()
	for _, ticker := range tickers {
		html, err := fetchLatin1(ctx, "https://www.fundamentus.com.br/detalhes.php?papel="+ticker, 10*time.Second)
		if err == nil {
			dados, perr := parseIndicadores(html)
			if perr == nil {
				if comPL {
					_, err = pool.Exec(ctx, updateSQL, dados.Preco, dados.PL, dados.PVP, dados.DY, time.Now(), ticker)
				} else {
					_, err = pool.Exec(ctx, updateSQL, dados.Preco, dados.PVP, dados.DY, time.Now(), ticker)
				}
				if err != nil {
					log.Printf("Erro ao atualizar %s: %v", ticker, err)
				}
			}
		}
		time.Sleep(400 * time.Millisecond)
	}
	return rows.Err()
}

func dividendosComRetry(ctx context.Context, rawURL string, parse func(string) ([]dividendo, error)) []dividendo {
	const tentativas = 3
	for attempt := 1; attempt <= tentativas; attempt++ {
		log.Printf("[Tentativa %d/%d] Buscando: %s", attempt, tentativas, rawURL)
		html, err := fetchLatin1(ctx, rawURL, 15*time.Second)
		if err == nil {
			lista, perr := parse(html)
			if perr == nil {
				return lista
			}
			err = perr
		}
		log.Printf("Aviso: erro na tentativa %d: %v", attempt, err)
		if attempt < tentativas {
			time.Sleep(5 * time.Second)
		}
	}
	return nil
}
