package httpapi

import (
	"log"
	"net/http"
	"sort"

	"divismart/backend/internal/db"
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
	acoes, err := db.QueryMaps(r.Context(), s.db, `
		SELECT
		  da.datapagamento AS "DataPagamento",
		  da.valorpagamento AS "ValorPagamento",
		  aa.quantidade AS "Quantidade",
		  a.ticker AS "Ticker",
		  a.descricao AS "Descricao"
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
		  f.segmento AS "Descricao"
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
	writeJSON(w, http.StatusOK, map[string]any{"fii": fiis, "acao": acoes})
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
	combined := map[string]float64{}
	for _, item := range acoes {
		data, _ := item["data"].(string)
		combined[data] += db.FloatFromNumeric(item["valor"])
	}
	for _, item := range fiis {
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
