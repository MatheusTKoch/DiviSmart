package httpapi

import (
	"fmt"
	"log"
	"math/big"
	"net/http"
	"sort"
	"strings"

	"divismart/backend/internal/db"
	"divismart/backend/internal/money"
)

func (s *Server) cotacoesLoad(w http.ResponseWriter, r *http.Request) {
	rows, err := db.QueryMaps(r.Context(), s.db,
		"SELECT ativo, valoratual FROM cotacoes ORDER BY ativo")
	if err != nil {
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	writeJSON(w, http.StatusOK, rows)
}

func (s *Server) ownsCarteira(r *http.Request, cID any) (bool, error) {
	id := identityOf(r)
	var one int
	err := s.db.QueryRow(r.Context(),
		`SELECT 1 FROM carteiras WHERE carteiraid = $1 AND userid = $2 AND deletedat IS NULL`,
		cID, id.UserID).Scan(&one)
	if err != nil {
		if err == errNoRows {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (s *Server) dividendosLoad(w http.ResponseWriter, r *http.Request) {
	body, err := readBody(r)
	if err != nil {
		log.Printf("Erro ao carregar dividendos: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	cID := sqlArg(body["cID"])
	inicio := sqlArg(body["dataInicial"])
	fim := sqlArg(body["dataFinal"])
	owned, err := s.ownsCarteira(r, cID)
	if err != nil {
		log.Printf("Erro ao carregar dividendos: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	if !owned {
		writeJSON(w, http.StatusOK, map[string]any{"fii": []any{}, "acao": []any{}, "tesouro": []any{}})
		return
	}
	acoes, err := db.QueryMaps(r.Context(), s.db, `
		SELECT
		  da.datapagamento AS "DataPagamento",
		  da.valorpagamento AS "ValorPagamento",
		  aa.quantidade AS "Quantidade",
		  a.ticker AS "Ticker",
		  a.descricao AS "Descricao",
		  da.datacom AS "DataCom",
		  da.tipoprovento AS "TipoProvento",
		  da.status AS "Status"
		FROM dividendos_acoes da
		JOIN acoes a ON da.acaoid = a.acaoid
		JOIN ativos_acoes aa ON a.acaoid = aa.acaoid
		WHERE aa.carteiraid = $1
		  AND aa.deletedat IS NULL
		  AND da.datapagamento >= $2
		  AND da.datapagamento <= $3
		ORDER BY da.datapagamento DESC`, cID, inicio, fim)
	if err != nil {
		log.Printf("Erro ao carregar dividendos: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	fiis, err := db.QueryMaps(r.Context(), s.db, `
		SELECT
		  df.datapagamento AS "DataPagamento",
		  df.valorpagamento AS "ValorPagamento",
		  af.quantidade AS "Quantidade",
		  f.ticker AS "Ticker",
		  f.segmento AS "Descricao",
		  df.datacom AS "DataCom",
		  df.tipoprovento AS "TipoProvento",
		  df.status AS "Status"
		FROM dividendos_fii df
		JOIN fundo_imobiliario f ON df.fiid = f.fundoimobiliarioid
		JOIN ativos_fii af ON f.fundoimobiliarioid = af.fiid
		WHERE af.carteiraid = $1
		  AND af.deletedat IS NULL
		  AND df.datapagamento >= $2
		  AND df.datapagamento <= $3
		ORDER BY df.datapagamento DESC`, cID, inicio, fim)
	if err != nil {
		log.Printf("Erro ao carregar dividendos: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	tesouro, err := db.QueryMaps(r.Context(), s.db, `
		SELECT
		  dt.datapagamento AS "DataPagamento",
		  dt.valorpagamento AS "ValorPagamento",
		  at.quantidade AS "Quantidade",
		  '' AS "Ticker",
		  t.descricao AS "Descricao",
		  dt.datacom AS "DataCom",
		  dt.tipoprovento AS "TipoProvento",
		  dt.status AS "Status"
		FROM dividendos_tesouro dt
		JOIN tesouro_direto t ON dt.tesouroid = t.tesouroid
		JOIN ativos_tesouro at ON t.tesouroid = at.tesouroid
		WHERE at.carteiraid = $1
		  AND at.deletedat IS NULL
		  AND dt.datapagamento >= $2
		  AND dt.datapagamento <= $3
		  AND (
		    dt.status = 'pago'
		    OR (COALESCE(dt.status, '') = '' AND dt.datapagamento::date <= CURRENT_DATE)
		  )
		ORDER BY dt.datapagamento DESC`, cID, inicio, fim)
	if err != nil {
		log.Printf("Erro ao carregar dividendos: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"fii": fiis, "acao": acoes, "tesouro": tesouro})
}

func (s *Server) dividendosAgenda(w http.ResponseWriter, r *http.Request) {
	body, err := readBody(r)
	if err != nil {
		log.Printf("Erro ao carregar agenda de dividendos: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	cID := sqlArg(body["cID"])
	inicio := sqlArg(body["dataInicial"])
	fim := sqlArg(body["dataFinal"])
	owned, err := s.ownsCarteira(r, cID)
	if err != nil {
		log.Printf("Erro ao carregar agenda de dividendos: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	if !owned {
		writeJSON(w, http.StatusOK, []any{})
		return
	}
	acoes, err := db.QueryMaps(r.Context(), s.db, `
		SELECT
		  'acao' AS "tipoAtivo",
		  a.ticker AS ticker,
		  a.descricao AS nome,
		  da.datapagamento AS "dataPagamento",
		  da.datacom AS "dataCom",
		  da.tipoprovento AS "tipoProvento",
		  da.status AS status,
		  da.valorpagamento AS "valorPorCota",
		  aa.quantidade AS quantidade
		FROM dividendos_acoes da
		JOIN acoes a ON da.acaoid = a.acaoid
		JOIN ativos_acoes aa ON a.acaoid = aa.acaoid
		WHERE aa.carteiraid = $1
		  AND aa.deletedat IS NULL
		  AND da.datapagamento >= $2
		  AND da.datapagamento <= $3
		ORDER BY da.datapagamento ASC`, cID, inicio, fim)
	if err != nil {
		log.Printf("Erro ao carregar agenda de dividendos: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	fiis, err := db.QueryMaps(r.Context(), s.db, `
		SELECT
		  'fii' AS "tipoAtivo",
		  f.ticker AS ticker,
		  f.segmento AS nome,
		  df.datapagamento AS "dataPagamento",
		  df.datacom AS "dataCom",
		  df.tipoprovento AS "tipoProvento",
		  df.status AS status,
		  df.valorpagamento AS "valorPorCota",
		  af.quantidade AS quantidade
		FROM dividendos_fii df
		JOIN fundo_imobiliario f ON df.fiid = f.fundoimobiliarioid
		JOIN ativos_fii af ON f.fundoimobiliarioid = af.fiid
		WHERE af.carteiraid = $1
		  AND af.deletedat IS NULL
		  AND df.datapagamento >= $2
		  AND df.datapagamento <= $3
		ORDER BY df.datapagamento ASC`, cID, inicio, fim)
	if err != nil {
		log.Printf("Erro ao carregar agenda de dividendos: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	tesouro, err := db.QueryMaps(r.Context(), s.db, `
		SELECT
		  'tesouro' AS "tipoAtivo",
		  '' AS ticker,
		  t.descricao AS nome,
		  dt.datapagamento AS "dataPagamento",
		  dt.datacom AS "dataCom",
		  dt.tipoprovento AS "tipoProvento",
		  dt.status AS status,
		  dt.valorpagamento AS "valorPorCota",
		  at.quantidade AS quantidade
		FROM dividendos_tesouro dt
		JOIN tesouro_direto t ON dt.tesouroid = t.tesouroid
		JOIN ativos_tesouro at ON t.tesouroid = at.tesouroid
		WHERE at.carteiraid = $1
		  AND at.deletedat IS NULL
		  AND dt.datapagamento >= $2
		  AND dt.datapagamento <= $3
		ORDER BY dt.datapagamento ASC`, cID, inicio, fim)
	if err != nil {
		log.Printf("Erro ao carregar agenda de dividendos: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	out := make([]map[string]any, 0, len(acoes)+len(fiis)+len(tesouro))
	for _, row := range append(append(acoes, fiis...), tesouro...) {
		row["valorTotal"] = valorTotalTexto(row["valorPorCota"], row["quantidade"])
		out = append(out, row)
	}
	writeJSON(w, http.StatusOK, out)
}

func valorTotalTexto(valor, quantidade any) string {
	vr, okV := money.Parse(fmt.Sprint(valor))
	qr, okQ := parseQuantidade(quantidade)
	if !okV || !okQ {
		return "0.00"
	}
	prod := new(big.Rat).Mul(vr, qr)
	return money.Format(prod, 2, false)
}

func parseQuantidade(v any) (*big.Rat, bool) {
	switch n := v.(type) {
	case int64:
		return new(big.Rat).SetInt64(n), true
	case int32:
		return new(big.Rat).SetInt64(int64(n)), true
	case int:
		return new(big.Rat).SetInt64(int64(n)), true
	case float64:
		return money.Parse(strings.TrimRight(strings.TrimRight(fmt.Sprintf("%f", n), "0"), "."))
	default:
		return money.Parse(fmt.Sprint(v))
	}
}

func (s *Server) chartDividendos(w http.ResponseWriter, r *http.Request) {
	body, err := readBody(r)
	if err != nil {
		log.Printf("Erro ao carregar dados de dividendos para o gráfico: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	cID := sqlArg(body["cID"])
	inicio := sqlArg(body["dataInicial"])
	fim := sqlArg(body["dataFinal"])
	owned, err := s.ownsCarteira(r, cID)
	if err != nil {
		log.Printf("Erro ao carregar dados de dividendos para o gráfico: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	if !owned {
		writeJSON(w, http.StatusOK, []any{})
		return
	}
	acoes, err := db.QueryMaps(r.Context(), s.db, `
		SELECT
		  TO_CHAR(da.datapagamento, 'YYYY-MM-DD') AS data,
		  SUM(da.valorpagamento * aa.quantidade) AS valor
		FROM dividendos_acoes da
		JOIN ativos_acoes aa ON da.acaoid = aa.acaoid
		WHERE aa.carteiraid = $1
		  AND aa.deletedat IS NULL
		  AND da.datapagamento >= $2
		  AND da.datapagamento <= $3
		GROUP BY TO_CHAR(da.datapagamento, 'YYYY-MM-DD')
		ORDER BY data`, cID, inicio, fim)
	if err != nil {
		log.Printf("Erro ao carregar dados de dividendos para o gráfico: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	fiis, err := db.QueryMaps(r.Context(), s.db, `
		SELECT
		  TO_CHAR(df.datapagamento, 'YYYY-MM-DD') AS data,
		  SUM(df.valorpagamento * af.quantidade) AS valor
		FROM dividendos_fii df
		JOIN ativos_fii af ON df.fiid = af.fiid
		WHERE af.carteiraid = $1
		  AND af.deletedat IS NULL
		  AND df.datapagamento >= $2
		  AND df.datapagamento <= $3
		GROUP BY TO_CHAR(df.datapagamento, 'YYYY-MM-DD')
		ORDER BY data`, cID, inicio, fim)
	if err != nil {
		log.Printf("Erro ao carregar dados de dividendos para o gráfico: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	tesouro, err := db.QueryMaps(r.Context(), s.db, `
		SELECT
		  TO_CHAR(dt.datapagamento, 'YYYY-MM-DD') AS data,
		  SUM(dt.valorpagamento * at.quantidade) AS valor
		FROM dividendos_tesouro dt
		JOIN ativos_tesouro at ON dt.tesouroid = at.tesouroid
		WHERE at.carteiraid = $1
		  AND at.deletedat IS NULL
		  AND dt.datapagamento >= $2
		  AND dt.datapagamento <= $3
		  AND (
		    dt.status = 'pago'
		    OR (COALESCE(dt.status, '') = '' AND dt.datapagamento::date <= CURRENT_DATE)
		  )
		GROUP BY TO_CHAR(dt.datapagamento, 'YYYY-MM-DD')
		ORDER BY data`, cID, inicio, fim)
	if err != nil {
		log.Printf("Erro ao carregar dados de dividendos para o gráfico: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	combined := map[string]float64{}
	for _, item := range acoes {
		data, _ := item["data"].(string)
		combined[data] += db.FloatFromNumeric(item["valor"])
	}
	for _, item := range fiis {
		data, _ := item["data"].(string)
		combined[data] += db.FloatFromNumeric(item["valor"])
	}
	for _, item := range tesouro {
		data, _ := item["data"].(string)
		combined[data] += db.FloatFromNumeric(item["valor"])
	}
	dates := make([]string, 0, len(combined))
	for date := range combined {
		dates = append(dates, date)
	}
	sort.Strings(dates)
	out := make([]map[string]any, 0, len(dates))
	for _, date := range dates {
		out = append(out, map[string]any{"data": date, "valor": combined[date]})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) ativosLoad(w http.ResponseWriter, r *http.Request) {
	acoes, err := db.QueryMaps(r.Context(), s.db,
		"SELECT acaoid, ticker, descricao FROM acoes ORDER BY ticker ASC")
	if err != nil {
		log.Printf("Erro ao carregar ativos de referência: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor ao carregar dados.")
		return
	}
	tesouro, err := db.QueryMaps(r.Context(), s.db,
		`SELECT tesouroid, descricao, investimentominimo, vencimento, codigotitulo
		FROM tesouro_direto
		WHERE disponivel
		ORDER BY descricao ASC`)
	if err != nil {
		log.Printf("Erro ao carregar ativos de referência: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor ao carregar dados.")
		return
	}
	fiis, err := db.QueryMaps(r.Context(), s.db,
		"SELECT fundoimobiliarioid, ticker, segmento FROM fundo_imobiliario ORDER BY ticker ASC")
	if err != nil {
		log.Printf("Erro ao carregar ativos de referência: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor ao carregar dados.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"acoes": acoes, "tesouro": tesouro, "fii": fiis,
	})
}

func (s *Server) noticias(w http.ResponseWriter, r *http.Request) {
	rows, err := db.QueryMaps(r.Context(), s.db,
		"SELECT noticiaid, titulo, resumo, fonte, link, dataatualizacao FROM noticias ORDER BY dataatualizacao DESC LIMIT 10")
	if err != nil {
		log.Printf("Erro ao buscar notícias: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno ao buscar notícias")
		return
	}
	writeJSON(w, http.StatusOK, rows)
}
