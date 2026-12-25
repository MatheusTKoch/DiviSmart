package store

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"divismart/backend/internal/ingest/b3"
	"divismart/backend/internal/ingest/beta"
	"divismart/backend/internal/ingest/cvm"
	"divismart/backend/internal/ingest/news"
	"divismart/backend/internal/ingest/tesouro"
	"divismart/backend/internal/ingest/yahoo"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store grava cada fonte na própria transação.
type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func (s *Store) begin(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) State(ctx context.Context, fonte string) (State, bool, error) {
	var cursor *time.Time
	var etag *string
	err := s.pool.QueryRow(ctx, `SELECT cursor, etag FROM ingest_state WHERE fonte = $1`, fonte).Scan(&cursor, &etag)
	if err != nil {
		if err == pgx.ErrNoRows {
			return State{}, false, nil
		}
		return State{}, false, err
	}
	st := State{Cursor: cursor}
	if etag != nil {
		st.ETag = *etag
	}
	return st, true, nil
}

func (s *Store) SetState(ctx context.Context, fonte string, cursor *time.Time, etag string) error {
	return s.begin(ctx, func(tx pgx.Tx) error {
		return putState(ctx, tx, fonte, cursor, etag)
	})
}

func putState(ctx context.Context, tx pgx.Tx, fonte string, cursor *time.Time, etag string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO ingest_state (fonte, cursor, etag, updated_at)
		VALUES ($1, $2, NULLIF($3, ''), NOW())
		ON CONFLICT (fonte) DO UPDATE SET
			cursor = EXCLUDED.cursor,
			etag = EXCLUDED.etag,
			updated_at = NOW()`, fonte, cursor, etag)
	return err
}

func (s *Store) ApplyPregao(ctx context.Context, in PregaoIn) error {
	return s.begin(ctx, func(tx pgx.Tx) error {
		for _, a := range in.Acoes {
			var atual string
			err := tx.QueryRow(ctx, `SELECT descricao FROM acoes WHERE ticker = $1`, a.Ticker).Scan(&atual)
			if err != nil && err != pgx.ErrNoRows {
				return err
			}
			if err == pgx.ErrNoRows {
				atual = ""
			}
			nome := b3.EscolherNome(atual, a.Crpn, a.Nomres, a.Ticker)
			if _, err := tx.Exec(ctx, `
				INSERT INTO acoes (ticker, descricao, precoatual, datapregao, isin, dataatualizacao)
				VALUES ($1, $2, $3, $4, NULLIF($5, ''), now())
				ON CONFLICT (ticker) DO UPDATE SET
					descricao = EXCLUDED.descricao,
					precoatual = COALESCE(EXCLUDED.precoatual, acoes.precoatual),
					datapregao = EXCLUDED.datapregao,
					isin = COALESCE(EXCLUDED.isin, acoes.isin),
					dataatualizacao = now()`,
				a.Ticker, nome, num(a.Preco), a.Data, isin12(a.ISIN)); err != nil {
				return err
			}
		}
		for _, f := range in.FIIs {
			var atual string
			err := tx.QueryRow(ctx, `SELECT segmento FROM fundo_imobiliario WHERE ticker = $1`, f.Ticker).Scan(&atual)
			if err != nil && err != pgx.ErrNoRows {
				return err
			}
			if err == pgx.ErrNoRows {
				atual = ""
			}
			var informe string
			err = tx.QueryRow(ctx, `
				SELECT nome FROM fii_informe
				WHERE isin = $1 AND nome IS NOT NULL AND btrim(nome) <> ''
				ORDER BY competencia DESC
				LIMIT 1`, isin12(f.ISIN)).Scan(&informe)
			if err != nil && err != pgx.ErrNoRows {
				return err
			}
			if err == pgx.ErrNoRows {
				informe = ""
			}
			if strings.TrimSpace(f.NomeInforme) != "" {
				informe = f.NomeInforme
			}
			nome := b3.EscolherNome(atual, informe, f.Nomres, f.Ticker)
			if _, err := tx.Exec(ctx, `
				INSERT INTO fundo_imobiliario (ticker, segmento, precoatual, datapregao, isin, dataatualizacao)
				VALUES ($1, $2, $3, $4, NULLIF($5, ''), now())
				ON CONFLICT (ticker) DO UPDATE SET
					segmento = EXCLUDED.segmento,
					precoatual = COALESCE(EXCLUDED.precoatual, fundo_imobiliario.precoatual),
					datapregao = EXCLUDED.datapregao,
					isin = COALESCE(EXCLUDED.isin, fundo_imobiliario.isin),
					dataatualizacao = now()`,
				f.Ticker, nome, num(f.Preco), f.Data, isin12(f.ISIN)); err != nil {
				return err
			}
		}
		if err := fechamentos(ctx, tx, in.Fechamentos); err != nil {
			return err
		}
		return putState(ctx, tx, "b3_pregao", &in.Data, "")
	})
}

func (s *Store) LimparMultiplos(ctx context.Context, data time.Time) error {
	return s.begin(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE acoes SET pl = NULL, pvp = NULL, dividendyield = NULL`); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE fundo_imobiliario SET dividendyield = NULL`); err != nil {
			return err
		}
		return putState(ctx, tx, "multiplos_limpos", &data, "")
	})
}

func (s *Store) ApplyTesouro(ctx context.Context, dataBase time.Time, etag string, titulos []tesouro.Titulo) error {
	return s.begin(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE tesouro_direto SET disponivel = false`); err != nil {
			return err
		}
		for _, t := range titulos {
			if _, err := tx.Exec(ctx, `
				INSERT INTO tesouro_direto
					(descricao, investimentominimo, vencimento, codigotitulo, taxacompra, data_base, disponivel, indexador)
				VALUES ($1, $2, $3, NULL, $4, $5, TRUE, $6)
				ON CONFLICT (descricao) DO UPDATE SET
					investimentominimo = EXCLUDED.investimentominimo,
					vencimento = EXCLUDED.vencimento,
					taxacompra = EXCLUDED.taxacompra,
					data_base = EXCLUDED.data_base,
					disponivel = TRUE,
					indexador = EXCLUDED.indexador,
					codigotitulo = COALESCE(EXCLUDED.codigotitulo, tesouro_direto.codigotitulo)`,
				t.Descricao, t.Minimo, t.Vencimento, t.Taxa, dataBase, t.Indexador); err != nil {
				return err
			}
		}
		return putState(ctx, tx, "tesouro", &dataBase, etag)
	})
}

func (s *Store) ApplyInformes(ctx context.Context, etag string, informes []cvm.Informe) error {
	return s.begin(ctx, func(tx pgx.Tx) error {
		const n = 1000
		for i := 0; i < len(informes); i += n {
			j := i + n
			if j > len(informes) {
				j = len(informes)
			}
			b := &pgx.Batch{}
			for _, inf := range informes[i:j] {
				isin, ok := isinChave(inf.ISIN)
				if !ok {
					if strings.TrimSpace(inf.ISIN) != "" {
						log.Printf("fonte=cvm_fii status=erro isin invalido ignorado (%d caracteres)", len(strings.TrimSpace(inf.ISIN)))
					}
					continue
				}
				b.Queue(`
					INSERT INTO fii_informe (isin, competencia, cnpj, nome, segmento_atuacao, valor_patrimonial, yield_mes)
					VALUES ($1, $2, NULLIF($3, ''), NULLIF($4, ''), NULLIF($5, ''), $6, $7)
					ON CONFLICT (isin, competencia) DO UPDATE SET
						cnpj = EXCLUDED.cnpj,
						nome = EXCLUDED.nome,
						segmento_atuacao = EXCLUDED.segmento_atuacao,
						valor_patrimonial = EXCLUDED.valor_patrimonial,
						yield_mes = EXCLUDED.yield_mes`,
					isin, inf.Competencia, inf.CNPJ, inf.Nome, inf.SegmentoAtuacao,
					num(inf.ValorPatrimonial), num(inf.YieldMes))
			}
			if b.Len() == 0 {
				continue
			}
			if err := sendBatch(ctx, tx, b); err != nil {
				return err
			}
		}
		if max, ok := cvm.MaiorCompetencia(informes); ok {
			return putState(ctx, tx, "cvm_fii", &max, etag)
		}
		return nil
	})
}

func (s *Store) RecalcularPVP(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE fundo_imobiliario f
		SET
			pvp = ROUND(f.precoatual / i.valor_patrimonial, 2),
			datacompetencia = i.competencia,
			valor_patrimonial = i.valor_patrimonial,
			segmento = CASE WHEN i.nome IS NOT NULL AND btrim(i.nome) <> '' THEN i.nome ELSE f.segmento END,
			segmento_atuacao = CASE
				WHEN i.segmento_atuacao IS NOT NULL AND btrim(i.segmento_atuacao) <> '' THEN i.segmento_atuacao
				ELSE f.segmento_atuacao
			END
		FROM (
			SELECT DISTINCT ON (isin) isin, competencia, valor_patrimonial, nome, segmento_atuacao
			FROM fii_informe
			WHERE valor_patrimonial > 0
			ORDER BY isin, competencia DESC
		) i
		WHERE f.isin = i.isin
		  AND f.precoatual > 0`)
	return err
}

func (s *Store) EnsureFIIs(ctx context.Context, rows []FIIIn) error {
	if len(rows) == 0 {
		return nil
	}
	return s.begin(ctx, func(tx pgx.Tx) error {
		for _, f := range rows {
			nome := strings.TrimSpace(f.NomeInforme)
			if nome == "" {
				nome = strings.TrimSpace(f.Nomres)
			}
			if nome == "" {
				nome = f.Ticker
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO fundo_imobiliario (ticker, segmento, isin, dataatualizacao)
				VALUES ($1, $2, NULLIF($3, ''), now())
				ON CONFLICT (ticker) DO UPDATE SET
					isin = COALESCE(fundo_imobiliario.isin, EXCLUDED.isin),
					segmento = CASE
						WHEN length(fundo_imobiliario.segmento) > 12 THEN fundo_imobiliario.segmento
						ELSE EXCLUDED.segmento
					END`, f.Ticker, nome, isin12(f.ISIN)); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) UpdateNomes(ctx context.Context, acoes, fiis map[string]string) error {
	return s.begin(ctx, func(tx pgx.Tx) error {
		for ticker, nome := range acoes {
			nome = strings.TrimSpace(nome)
			if nome == "" || !tickerOK(ticker) {
				continue
			}
			if _, err := tx.Exec(ctx, `UPDATE acoes SET descricao = $2 WHERE ticker = $1`, ticker, nome); err != nil {
				return err
			}
		}
		for ticker, nome := range fiis {
			nome = strings.TrimSpace(nome)
			if nome == "" || !tickerOK(ticker) {
				continue
			}
			if _, err := tx.Exec(ctx, `
				UPDATE fundo_imobiliario
				SET segmento = $2
				WHERE ticker = $1 AND length(segmento) <= 12`, ticker, nome); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) Precos(ctx context.Context, ticker string, inicio, fim time.Time) ([]beta.Barra, error) {
	return barras(ctx, s.pool, `
		SELECT to_char(data, 'YYYY-MM-DD'), fechamento::text
		FROM precos_fechamento
		WHERE ticker = $1 AND data >= $2 AND data <= $3
		ORDER BY data`, ticker, inicio, fim)
}

func (s *Store) Indice(ctx context.Context, simbolo string, inicio, fim time.Time) ([]beta.Barra, error) {
	return barras(ctx, s.pool, `
		SELECT to_char(data, 'YYYY-MM-DD'), fechamento::text
		FROM indices_fechamento
		WHERE simbolo = $1 AND data >= $2 AND data <= $3
		ORDER BY data`, simbolo, inicio, fim)
}

func barras(ctx context.Context, pool *pgxpool.Pool, sql string, args ...any) ([]beta.Barra, error) {
	rows, err := pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []beta.Barra
	for rows.Next() {
		var data, preco string
		if err := rows.Scan(&data, &preco); err != nil {
			return nil, err
		}
		f, err := strconv.ParseFloat(preco, 64)
		if err != nil {
			continue
		}
		out = append(out, beta.Barra{Data: data, Close: f})
	}
	return out, rows.Err()
}

func (s *Store) AcoesBeta(ctx context.Context) ([]AcaoBeta, error) {
	rows, err := s.pool.Query(ctx, `SELECT ticker, beta::text FROM acoes ORDER BY ticker`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AcaoBeta
	for rows.Next() {
		var ticker string
		var betaText *string
		if err := rows.Scan(&ticker, &betaText); err != nil {
			return nil, err
		}
		item := AcaoBeta{Ticker: ticker}
		if betaText != nil && *betaText != "" {
			if f, err := strconv.ParseFloat(*betaText, 64); err == nil {
				item.Beta = &f
			}
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) SetBeta(ctx context.Context, ticker string, valor float64) error {
	_, err := s.pool.Exec(ctx, `UPDATE acoes SET beta = $2 WHERE ticker = $1`, ticker, fmt.Sprintf("%.4f", valor))
	return err
}

func (s *Store) UpsertIndice(ctx context.Context, simbolo string, barrasYahoo []yahoo.Bar, somenteFaltantes bool) error {
	if len(barrasYahoo) == 0 {
		return nil
	}
	conflict := `ON CONFLICT (simbolo, data) DO UPDATE SET fechamento = EXCLUDED.fechamento`
	if somenteFaltantes {
		conflict = `ON CONFLICT (simbolo, data) DO NOTHING`
	}
	sql := `INSERT INTO indices_fechamento (simbolo, data, fechamento) VALUES ($1, $2, $3) ` + conflict
	return s.begin(ctx, func(tx pgx.Tx) error {
		const n = 1000
		for i := 0; i < len(barrasYahoo); i += n {
			j := i + n
			if j > len(barrasYahoo) {
				j = len(barrasYahoo)
			}
			b := &pgx.Batch{}
			for _, bar := range barrasYahoo[i:j] {
				dia, err := time.Parse("2006-01-02", bar.Data)
				if err != nil || bar.Close <= 0 {
					continue
				}
				b.Queue(sql, simbolo, dia, fmt.Sprintf("%.4f", bar.Close))
			}
			if b.Len() == 0 {
				continue
			}
			if err := sendBatch(ctx, tx, b); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) UpsertCotacao(ctx context.Context, nome, valor string, quando time.Time) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO cotacoes (ativo, valoratual, dataatualizacao)
		VALUES ($1, $2, $3)
		ON CONFLICT (ativo)
		DO UPDATE SET valoratual = EXCLUDED.valoratual, dataatualizacao = EXCLUDED.dataatualizacao`,
		nome, valor, quando)
	return err
}

func (s *Store) ApplyNews(ctx context.Context, itens []news.Item) error {
	return s.begin(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM noticias WHERE dataatualizacao < CURRENT_DATE`); err != nil {
			return err
		}
		for _, item := range itens {
			if item.Link == "" {
				continue
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO noticias (titulo, resumo, fonte, link, dataatualizacao)
				VALUES ($1, $2, $3, $4, $5)
				ON CONFLICT (link) DO NOTHING`,
				item.Titulo, item.Resumo, item.Fonte, item.Link, item.Quando); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) UpsertFechamentos(ctx context.Context, rows []Fechamento) error {
	if len(rows) == 0 {
		return nil
	}
	return s.begin(ctx, func(tx pgx.Tx) error {
		return fechamentos(ctx, tx, rows)
	})
}

func (s *Store) EnsureCatalogo(ctx context.Context, acoes []AcaoIn, fiis []FIIIn) error {
	return s.begin(ctx, func(tx pgx.Tx) error {
		atuaisA, err := descricoes(ctx, tx, `SELECT ticker, descricao FROM acoes`)
		if err != nil {
			return err
		}
		for _, a := range acoes {
			nome := b3.EscolherNome(atuaisA[a.Ticker], a.Crpn, a.Nomres, a.Ticker)
			if _, err := tx.Exec(ctx, `
				INSERT INTO acoes (ticker, descricao, precoatual, datapregao, isin, dataatualizacao)
				VALUES ($1, $2, $3, $4, NULLIF($5, ''), now())
				ON CONFLICT (ticker) DO UPDATE SET
					descricao = EXCLUDED.descricao,
					precoatual = CASE
						WHEN acoes.datapregao IS NULL OR acoes.datapregao < EXCLUDED.datapregao THEN EXCLUDED.precoatual
						ELSE acoes.precoatual
					END,
					datapregao = CASE
						WHEN acoes.datapregao IS NULL OR acoes.datapregao < EXCLUDED.datapregao THEN EXCLUDED.datapregao
						ELSE acoes.datapregao
					END,
					isin = COALESCE(EXCLUDED.isin, acoes.isin),
					dataatualizacao = CASE
						WHEN acoes.datapregao IS NULL OR acoes.datapregao < EXCLUDED.datapregao THEN now()
						ELSE acoes.dataatualizacao
					END`,
				a.Ticker, nome, num(a.Preco), a.Data, isin12(a.ISIN)); err != nil {
				return err
			}
		}
		atuaisF, err := descricoes(ctx, tx, `SELECT ticker, segmento FROM fundo_imobiliario`)
		if err != nil {
			return err
		}
		for _, f := range fiis {
			longo := f.NomeInforme
			nome := b3.EscolherNome(atuaisF[f.Ticker], longo, f.Nomres, f.Ticker)
			if _, err := tx.Exec(ctx, `
				INSERT INTO fundo_imobiliario (ticker, segmento, precoatual, datapregao, isin, dataatualizacao)
				VALUES ($1, $2, $3, $4, NULLIF($5, ''), now())
				ON CONFLICT (ticker) DO UPDATE SET
					segmento = EXCLUDED.segmento,
					precoatual = CASE
						WHEN fundo_imobiliario.datapregao IS NULL OR fundo_imobiliario.datapregao < EXCLUDED.datapregao THEN EXCLUDED.precoatual
						ELSE fundo_imobiliario.precoatual
					END,
					datapregao = CASE
						WHEN fundo_imobiliario.datapregao IS NULL OR fundo_imobiliario.datapregao < EXCLUDED.datapregao THEN EXCLUDED.datapregao
						ELSE fundo_imobiliario.datapregao
					END,
					isin = COALESCE(EXCLUDED.isin, fundo_imobiliario.isin),
					dataatualizacao = CASE
						WHEN fundo_imobiliario.datapregao IS NULL OR fundo_imobiliario.datapregao < EXCLUDED.datapregao THEN now()
						ELSE fundo_imobiliario.dataatualizacao
					END`,
				f.Ticker, nome, num(f.Preco), f.Data, isin12(f.ISIN)); err != nil {
				return err
			}
		}
		return nil
	})
}

func descricoes(ctx context.Context, tx pgx.Tx, sql string) (map[string]string, error) {
	rows, err := tx.Query(ctx, sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var ticker, nome string
		if err := rows.Scan(&ticker, &nome); err != nil {
			return nil, err
		}
		out[ticker] = nome
	}
	return out, rows.Err()
}

func fechamentos(ctx context.Context, tx pgx.Tx, rows []Fechamento) error {
	const n = 1000
	for i := 0; i < len(rows); i += n {
		j := i + n
		if j > len(rows) {
			j = len(rows)
		}
		b := &pgx.Batch{}
		for _, row := range rows[i:j] {
			if row.Preco == "" || !tickerOK(row.Ticker) {
				continue
			}
			b.Queue(`
				INSERT INTO precos_fechamento (ticker, data, fechamento)
				VALUES ($1, $2, $3)
				ON CONFLICT (ticker, data) DO UPDATE SET fechamento = EXCLUDED.fechamento`,
				row.Ticker, row.Data, row.Preco)
		}
		if b.Len() == 0 {
			continue
		}
		if err := sendBatch(ctx, tx, b); err != nil {
			return err
		}
	}
	return nil
}

func sendBatch(ctx context.Context, tx pgx.Tx, b *pgx.Batch) error {
	br := tx.SendBatch(ctx, b)
	defer br.Close()
	for i := 0; i < b.Len(); i++ {
		if _, err := br.Exec(); err != nil {
			return err
		}
	}
	return nil
}

func num(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}

func isin12(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	if len(s) > 12 {
		return ""
	}
	return s
}

func isinChave(s string) (string, bool) {
	s = strings.ToUpper(strings.TrimSpace(s))
	if s == "" || len(s) > 12 {
		return "", false
	}
	return s, true
}

func (s *Store) CatalogoAcoes(ctx context.Context) ([]CatalogoAtivo, error) {
	return s.catalogoAtivos(ctx, `SELECT acaoid, ticker, COALESCE(isin, '') FROM acoes ORDER BY ticker`)
}

func (s *Store) CatalogoFIIs(ctx context.Context) ([]CatalogoAtivo, error) {
	return s.catalogoAtivos(ctx, `SELECT fundoimobiliarioid, ticker, COALESCE(isin, '') FROM fundo_imobiliario ORDER BY ticker`)
}

func (s *Store) catalogoAtivos(ctx context.Context, sql string) ([]CatalogoAtivo, error) {
	rows, err := s.pool.Query(ctx, sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CatalogoAtivo
	for rows.Next() {
		var item CatalogoAtivo
		if err := rows.Scan(&item.ID, &item.Ticker, &item.ISIN); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) CatalogoTesouro(ctx context.Context) ([]CatalogoTesouro, error) {
	rows, err := s.pool.Query(ctx, `SELECT tesouroid, descricao FROM tesouro_direto`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CatalogoTesouro
	for rows.Next() {
		var item CatalogoTesouro
		if err := rows.Scan(&item.ID, &item.Descricao); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) UpsertDividendosAcoes(ctx context.Context, rows []DividendoIn) error {
	return s.upsertDividendos(ctx, `
		INSERT INTO dividendos_acoes (datapagamento, valorpagamento, acaoid, datacom, tipoprovento, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (acaoid, datapagamento, tipoprovento) DO UPDATE SET
			valorpagamento = EXCLUDED.valorpagamento,
			datacom = EXCLUDED.datacom,
			status = EXCLUDED.status`, rows)
}

func (s *Store) UpsertDividendosFII(ctx context.Context, rows []DividendoIn) error {
	return s.upsertDividendos(ctx, `
		INSERT INTO dividendos_fii (datapagamento, valorpagamento, fiid, datacom, tipoprovento, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (fiid, datapagamento, tipoprovento) DO UPDATE SET
			valorpagamento = EXCLUDED.valorpagamento,
			datacom = EXCLUDED.datacom,
			status = EXCLUDED.status`, rows)
}

func (s *Store) UpsertDividendosTesouro(ctx context.Context, rows []DividendoIn) error {
	return s.upsertDividendos(ctx, `
		INSERT INTO dividendos_tesouro (datapagamento, valorpagamento, tesouroid, datacom, tipoprovento, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (tesouroid, datapagamento, tipoprovento) DO UPDATE SET
			valorpagamento = EXCLUDED.valorpagamento,
			datacom = EXCLUDED.datacom,
			status = EXCLUDED.status`, rows)
}

func (s *Store) upsertDividendos(ctx context.Context, sql string, rows []DividendoIn) error {
	if len(rows) == 0 {
		return nil
	}
	return s.begin(ctx, func(tx pgx.Tx) error {
		for _, row := range rows {
			if row.AtivoID == 0 || row.Valor == "" || row.TipoProvento == "" {
				continue
			}
			if _, err := tx.Exec(ctx, sql, row.DataPagamento, row.Valor, row.AtivoID, row.DataCom, row.TipoProvento, row.Status); err != nil {
				return err
			}
		}
		return nil
	})
}

func tickerOK(s string) bool {
	if s == "" || len(s) > 6 {
		return false
	}
	for _, r := range s {
		if (r < 'A' || r > 'Z') && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}
