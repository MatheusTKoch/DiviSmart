package httpapi

import (
	"log"
	"net/http"

	"divismart/backend/internal/db"
)

func (s *Server) carteiraCreate(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)
	body, err := readBody(r)
	if err != nil {
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	_, err = s.db.Exec(r.Context(),
		"INSERT INTO carteiras (nome, userId) values ($1, $2)",
		fieldString(body, "carteira"), id.UserID)
	if err != nil {
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	writeText(w, http.StatusOK, "fecharModal")
}

func (s *Server) carteiraLoad(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)
	rows, err := db.QueryMaps(r.Context(), s.db,
		"SELECT * FROM carteiras where userId = $1 and deletedAt IS NULL", id.UserID)
	if err != nil {
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		mapped := map[string]any{
			"carteiraid": row["carteiraid"],
			"nome":       row["nome"],
			"userid":     row["userid"],
			"deletedat":  row["deletedat"],
			"CarteiraID": row["carteiraid"],
			"Nome":       row["nome"],
		}
		out = append(out, mapped)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) carteiraName(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)
	body, err := readBody(r)
	if err != nil {
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	rows, err := db.QueryMaps(r.Context(), s.db,
		"SELECT * FROM carteiras where userId = $1 and CarteiraID = $2 and deletedAt IS NULL",
		id.UserID, sqlArg(body["cID"]))
	if err != nil {
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	writeJSON(w, http.StatusOK, rows)
}

func (s *Server) carteiraDados(w http.ResponseWriter, r *http.Request) {
	body, err := readBody(r)
	if err != nil {
		log.Printf("Erro na rota /carteira_dados: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	cID := sqlArg(body["cID"])
	acoes, err := db.ScanFloat(r.Context(), s.db,
		"SELECT sum(ValorInvestido) as total FROM ativos_acoes WHERE carteiraID = $1 AND deletedAt IS NULL", cID)
	if err != nil {
		log.Printf("Erro na rota /carteira_dados: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	fii, err := db.ScanFloat(r.Context(), s.db,
		"SELECT sum(ValorInvestido) as total FROM ativos_fii WHERE carteiraID = $1 AND deletedAt IS NULL", cID)
	if err != nil {
		log.Printf("Erro na rota /carteira_dados: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	renda, err := db.ScanFloat(r.Context(), s.db,
		"SELECT sum(ValorInvestido) as total FROM ativos_tesouro WHERE carteiraID = $1 AND deletedAt IS NULL", cID)
	if err != nil {
		log.Printf("Erro na rota /carteira_dados: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	qAcoes, err := db.ScanCount(r.Context(), s.db,
		"SELECT count(*) as count FROM ativos_acoes WHERE carteiraID = $1 AND deletedAt IS NULL", cID)
	if err != nil {
		log.Printf("Erro na rota /carteira_dados: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	qFii, err := db.ScanCount(r.Context(), s.db,
		"SELECT count(*) as count FROM ativos_fii WHERE carteiraID = $1 AND deletedAt IS NULL", cID)
	if err != nil {
		log.Printf("Erro na rota /carteira_dados: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	qRenda, err := db.ScanCount(r.Context(), s.db,
		"SELECT count(*) as count FROM ativos_tesouro WHERE carteiraID = $1 AND deletedAt IS NULL", cID)
	if err != nil {
		log.Printf("Erro na rota /carteira_dados: %v", err)
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"valores":             acoes + fii + renda,
		"quantidade":          qAcoes + qFii + qRenda,
		"acoes":               acoes,
		"fii":                 fii,
		"rendaFixa":           renda,
		"acoesQuantidade":     qAcoes,
		"fiiQuantidade":       qFii,
		"rendaFixaQuantidade": qRenda,
	})
}

func (s *Server) carteiraDelete(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)
	body, err := readBody(r)
	if err != nil {
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	carteiraID := sqlArg(body["carteiraID"])
	if _, err := s.db.Exec(r.Context(),
		"UPDATE carteiras SET deletedAt = now() WHERE carteiraId = $1 AND userId = $2",
		carteiraID, id.UserID); err != nil {
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	if _, err := s.db.Exec(r.Context(),
		"UPDATE ativos_acoes SET deletedAt = now() WHERE carteiraId = $1", carteiraID); err != nil {
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	if _, err := s.db.Exec(r.Context(),
		"UPDATE ativos_fii SET deletedAt = now() WHERE carteiraId = $1", carteiraID); err != nil {
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	writeText(w, http.StatusOK, "Carteira deletada!")
}

func (s *Server) acoesCadastro(w http.ResponseWriter, r *http.Request) {
	s.insertHolding(w, r, `
		INSERT INTO ativos_acoes (quantidade, valorinvestido, datacadastro, carteiraid, acaoid)
		values ($1, $2, now(), $3, $4)`, "quantidade", "valorInvestido", "cID", "acaoID")
}

func (s *Server) fiiCadastro(w http.ResponseWriter, r *http.Request) {
	s.insertHolding(w, r, `
		INSERT INTO ativos_fii (quantidade, valorinvestido, datacadastro, carteiraid, fiid)
		values ($1, $2, now(), $3, $4)`, "quantidade", "valorInvestido", "cID", "fiiID")
}

func (s *Server) tesouroCadastro(w http.ResponseWriter, r *http.Request) {
	s.insertHolding(w, r, `
		INSERT INTO ativos_tesouro (quantidade, valorinvestido, datacadastro, carteiraid, tesouroid)
		values ($1, $2, now(), $3, $4)`, "quantidade", "valorInvestido", "cID", "tesID")
}

func (s *Server) insertHolding(w http.ResponseWriter, r *http.Request, sql string, keys ...string) {
	body, err := readBody(r)
	if err != nil {
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	args := make([]any, len(keys))
	for i, key := range keys {
		args[i] = sqlArg(body[key])
	}
	if _, err := s.db.Exec(r.Context(), sql, args...); err != nil {
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor")
		return
	}
	writeText(w, http.StatusOK, "Cadastro realizado com sucesso!")
}

func (s *Server) carteiraAtivos(w http.ResponseWriter, r *http.Request) {
	body, err := readBody(r)
	if err != nil {
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor ao buscar ativos.")
		return
	}
	if missing(body["cID"]) {
		writeText(w, http.StatusBadRequest, "ID da carteira é obrigatório.")
		return
	}
	cID := sqlArg(body["cID"])
	acoes, err := db.QueryMaps(r.Context(), s.db, `
		SELECT
		  a.acaoid AS id,
		  a.ticker,
		  a.descricao,
		  a.precoatual,
		  a.pl,
		  a.pvp,
		  a.dividendyield,
		  a.beta,
		  a.dataatualizacao,
		  a.datapregao,
		  aa.quantidade,
		  aa.valorinvestido,
		  'Ações' AS tipo
		FROM ativos_acoes aa
		JOIN acoes a ON aa.acaoid = a.acaoid
		WHERE aa.carteiraid = $1 AND aa.deletedat IS NULL`, cID)
	if err != nil {
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor ao buscar ativos.")
		return
	}
	fiis, err := db.QueryMaps(r.Context(), s.db, `
		SELECT
		  f.fundoimobiliarioid AS id,
		  f.ticker,
		  f.segmento AS descricao,
		  f.precoatual,
		  NULL AS pl,
		  f.pvp,
		  f.dividendyield,
		  f.dataatualizacao,
		  f.datapregao,
		  f.datacompetencia,
		  f.segmento_atuacao,
		  af.quantidade,
		  af.valorinvestido,
		  'FIIs' AS tipo
		FROM ativos_fii af
		JOIN fundo_imobiliario f ON af.fiid = f.fundoimobiliarioid
		WHERE af.carteiraid = $1 AND af.deletedat IS NULL`, cID)
	if err != nil {
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor ao buscar ativos.")
		return
	}
	tesouro, err := db.QueryMaps(r.Context(), s.db, `
		SELECT
		  t.tesouroid AS id,
		  NULL AS ticker,
		  t.descricao,
		  t.investimentominimo,
		  t.vencimento,
		  t.codigotitulo,
		  t.taxacompra,
		  t.indexador,
		  NULL AS precoatual,
		  NULL AS pl,
		  NULL AS pvp,
		  NULL AS dividendyield,
		  NULL AS beta,
		  NULL AS dataatualizacao,
		  at.quantidade,
		  at.valorinvestido,
		  'Tesouro Direto' AS tipo
		FROM ativos_tesouro at
		JOIN tesouro_direto t ON at.tesouroid = t.tesouroid
		WHERE at.carteiraid = $1 AND at.deletedat IS NULL`, cID)
	if err != nil {
		writeText(w, http.StatusInternalServerError, "Erro interno no servidor ao buscar ativos.")
		return
	}
	out := make([]map[string]any, 0, len(acoes)+len(fiis)+len(tesouro))
	out = append(out, acoes...)
	out = append(out, fiis...)
	out = append(out, tesouro...)
	writeJSON(w, http.StatusOK, out)
}
