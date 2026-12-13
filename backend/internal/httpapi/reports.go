package httpapi

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"divismart/backend/internal/db"
	"divismart/backend/internal/pdf"
)

func (s *Server) relatoriosLoad(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)
	body, err := readBody(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Parâmetros incompletos para geração de relatório."})
		return
	}
	if missing(body["cID"]) || missing(body["tipo"]) || missing(body["dataInicial"]) || missing(body["dataFinal"]) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Parâmetros incompletos para geração de relatório."})
		return
	}
	cID := sqlArg(body["cID"])
	tipo := fieldString(body, "tipo")
	dataInicial := fieldString(body, "dataInicial")
	dataFinal := fieldString(body, "dataFinal")

	var nome string
	err = s.db.QueryRow(r.Context(),
		"SELECT nome FROM carteiras WHERE carteiraid = $1 AND userid = $2",
		cID, id.UserID).Scan(&nome)
	if err != nil {
		if err == errNoRows {
			writeJSON(w, http.StatusNotFound, map[string]string{"message": "Carteira não encontrada."})
			return
		}
		log.Printf("Erro interno ao gerar PDF no servidor: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Erro interno no servidor ao processar relatório."})
		return
	}

	acoes, err := s.reportItems(r, `
		SELECT aa.quantidade, aa.valorinvestido, a.ticker, a.descricao
		FROM ativos_acoes aa
		JOIN acoes a ON aa.acaoid = a.acaoid
		WHERE aa.carteiraid = $1 AND aa.deletedat IS NULL AND aa.datacadastro BETWEEN $2 AND $3`,
		cID, dataInicial, dataFinal, true)
	if err != nil {
		log.Printf("Erro interno ao gerar PDF no servidor: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Erro interno no servidor ao processar relatório."})
		return
	}
	fiis, err := s.reportItems(r, `
		SELECT af.quantidade, af.valorinvestido, f.ticker, f.segmento as descricao
		FROM ativos_fii af
		JOIN fundo_imobiliario f ON af.fiid = f.fundoimobiliarioid
		WHERE af.carteiraid = $1 AND af.deletedat IS NULL AND af.datacadastro BETWEEN $2 AND $3`,
		cID, dataInicial, dataFinal, true)
	if err != nil {
		log.Printf("Erro interno ao gerar PDF no servidor: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Erro interno no servidor ao processar relatório."})
		return
	}
	tesouro, err := s.reportItems(r, `
		SELECT at.quantidade, at.valorinvestido, t.descricao
		FROM ativos_tesouro at
		JOIN tesouro_direto t ON at.tesouroid = t.tesouroid
		WHERE at.carteiraid = $1 AND at.deletedat IS NULL AND at.datacadastro BETWEEN $2 AND $3`,
		cID, dataInicial, dataFinal, false)
	if err != nil {
		log.Printf("Erro interno ao gerar PDF no servidor: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Erro interno no servidor ao processar relatório."})
		return
	}
	if len(acoes) == 0 && len(fiis) == 0 && len(tesouro) == 0 {
		writeJSON(w, http.StatusOK, map[string]string{
			"message": "Nenhuma movimentação ou ativo encontrado para o período selecionado.",
		})
		return
	}

	raw, err := pdf.Render(pdf.Data{
		NomeCarteira: nome,
		DataInicial:  dataInicial,
		DataFinal:    dataFinal,
		Tipo:         tipo,
		Acoes:        acoes,
		Fiis:         fiis,
		Tesouro:      tesouro,
	})
	if err != nil {
		log.Printf("Erro interno ao gerar PDF no servidor: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Erro interno no servidor ao processar relatório."})
		return
	}
	filename := "relatorio_" + strings.NewReplacer("\r", "", "\n", "").Replace(tipo) + ".pdf"
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}

func (s *Server) reportItems(r *http.Request, sql string, cID, inicio, fim any, withTicker bool) ([]pdf.Item, error) {
	rows, err := db.QueryMaps(r.Context(), s.db, sql, cID, inicio, fim)
	if err != nil {
		return nil, err
	}
	items := make([]pdf.Item, 0, len(rows))
	for _, row := range rows {
		item := pdf.Item{
			Descricao:      fmtString(row["descricao"]),
			Quantidade:     fmtString(row["quantidade"]),
			ValorInvestido: db.FloatFromNumeric(row["valorinvestido"]),
		}
		if withTicker {
			item.Ticker = fmtString(row["ticker"])
		}
		items = append(items, item)
	}
	return items, nil
}

func fmtString(v any) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	default:
		return fmtAny(t)
	}
}

func fmtAny(v any) string {
	return strings.TrimSpace(strings.ReplaceAll(
		strings.ReplaceAll(sprint(v), "\n", " "), "\r", " "))
}

func sprint(v any) string {
	return fmt.Sprint(v)
}
