package cvm

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"divismart/backend/internal/money"
	"golang.org/x/text/encoding/charmap"
)

// Informe é uma competência de FII negociado em bolsa.
type Informe struct {
	ISIN             string
	Competencia      time.Time
	CNPJ             string
	Nome             string
	SegmentoAtuacao  string
	ValorPatrimonial string
	YieldMes         string
}

// Parse junta geral e complemento pela maior versão de cada CNPJ e competência.
// Mercado diferente de S fica de fora. yield_mes negativo é preservado.
func Parse(geral, complemento []byte) ([]Informe, error) {
	gRows, gCol, err := readCSV(geral)
	if err != nil {
		return nil, fmt.Errorf("geral: %w", err)
	}
	for _, need := range []string{"CNPJ_Fundo_Classe", "Data_Referencia", "Versao", "Codigo_ISIN", "Mercado_Negociacao_Bolsa"} {
		if _, ok := gCol[need]; !ok {
			return nil, fmt.Errorf("coluna ausente: %s", need)
		}
	}
	if _, ok := gCol["Nome_Fundo_Classe"]; !ok {
		log.Printf("cvm: coluna Nome_Fundo_Classe ausente")
	}
	if _, ok := gCol["Segmento_Atuacao"]; !ok {
		log.Printf("cvm: coluna Segmento_Atuacao ausente")
	}
	cRows, cCol, err := readCSV(complemento)
	if err != nil {
		return nil, fmt.Errorf("complemento: %w", err)
	}
	for _, need := range []string{"CNPJ_Fundo_Classe", "Data_Referencia", "Versao", "Valor_Patrimonial_Cotas", "Percentual_Dividend_Yield_Mes"} {
		if _, ok := cCol[need]; !ok {
			return nil, fmt.Errorf("coluna ausente: %s", need)
		}
	}

	type chave struct {
		cnpj string
		data string
	}
	type geralRow struct {
		versao  int
		isin    string
		mercado string
		nome    string
		segment string
		cnpj    string
		comp    time.Time
	}
	best := map[chave]geralRow{}
	for _, row := range gRows {
		cnpj := strings.TrimSpace(cell(row, gCol, "CNPJ_Fundo_Classe"))
		data := strings.TrimSpace(cell(row, gCol, "Data_Referencia"))
		versao, ok := atoi(cell(row, gCol, "Versao"))
		comp, okD := parseData(data)
		if cnpj == "" || !ok || !okD {
			continue
		}
		k := chave{cnpj: cnpj, data: comp.Format("2006-01-02")}
		cur := geralRow{
			versao:  versao,
			isin:    strings.ToUpper(strings.TrimSpace(cell(row, gCol, "Codigo_ISIN"))),
			mercado: strings.ToUpper(strings.TrimSpace(cell(row, gCol, "Mercado_Negociacao_Bolsa"))),
			nome:    strings.TrimSpace(cell(row, gCol, "Nome_Fundo_Classe")),
			segment: strings.TrimSpace(cell(row, gCol, "Segmento_Atuacao")),
			cnpj:    cnpj,
			comp:    comp,
		}
		if prev, exists := best[k]; !exists || versao > prev.versao {
			best[k] = cur
		}
	}

	type compKey struct {
		cnpj   string
		data   string
		versao int
	}
	compMap := map[compKey]struct{ vp, yield string }{}
	for _, row := range cRows {
		cnpj := strings.TrimSpace(cell(row, cCol, "CNPJ_Fundo_Classe"))
		comp, okD := parseData(cell(row, cCol, "Data_Referencia"))
		versao, ok := atoi(cell(row, cCol, "Versao"))
		if cnpj == "" || !ok || !okD {
			continue
		}
		compMap[compKey{cnpj: cnpj, data: comp.Format("2006-01-02"), versao: versao}] = struct{ vp, yield string }{
			vp:    norm(cell(row, cCol, "Valor_Patrimonial_Cotas")),
			yield: norm(cell(row, cCol, "Percentual_Dividend_Yield_Mes")),
		}
	}

	var out []Informe
	for _, g := range best {
		if g.mercado != "S" || g.isin == "" {
			continue
		}
		extra := compMap[compKey{cnpj: g.cnpj, data: g.comp.Format("2006-01-02"), versao: g.versao}]
		out = append(out, Informe{
			ISIN:             g.isin,
			Competencia:      g.comp,
			CNPJ:             g.cnpj,
			Nome:             g.nome,
			SegmentoAtuacao:  g.segment,
			ValorPatrimonial: extra.vp,
			YieldMes:         extra.yield,
		})
	}
	return out, nil
}

// CamposPVP devolve os campos do fundo. Não inclui dividendyield.
// Sem VP positivo, não devolve mapa (o P/VP antigo permanece).
func CamposPVP(preco string, inf Informe) map[string]string {
	precoR, ok := money.Parse(preco)
	if !ok || precoR.Sign() <= 0 {
		return nil
	}
	vp, ok := money.Parse(inf.ValorPatrimonial)
	if !ok || vp.Sign() <= 0 {
		return nil
	}
	pvp, ok := money.Quo(precoR, vp, 2)
	if !ok {
		return nil
	}
	m := map[string]string{
		"pvp":             pvp,
		"datacompetencia": inf.Competencia.Format("2006-01-02"),
	}
	if strings.TrimSpace(inf.Nome) != "" {
		m["segmento"] = strings.TrimSpace(inf.Nome)
	}
	if strings.TrimSpace(inf.SegmentoAtuacao) != "" {
		m["segmento_atuacao"] = strings.TrimSpace(inf.SegmentoAtuacao)
	}
	return m
}

// MaiorCompetencia é o cursor cvm_fii.
func MaiorCompetencia(lista []Informe) (time.Time, bool) {
	var max time.Time
	var ok bool
	for _, inf := range lista {
		if !ok || inf.Competencia.After(max) {
			max = inf.Competencia
			ok = true
		}
	}
	return max, ok
}

// CSVsDoZip lê geral e complemento e ignora ativo_passivo.
func CSVsDoZip(body []byte, ano int) (geral, complemento []byte, err error) {
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return nil, nil, err
	}
	wantG := fmt.Sprintf("inf_mensal_fii_geral_%d.csv", ano)
	wantC := fmt.Sprintf("inf_mensal_fii_complemento_%d.csv", ano)
	for _, f := range zr.File {
		base := baseName(f.Name)
		var dest *[]byte
		switch {
		case strings.EqualFold(base, wantG):
			dest = &geral
		case strings.EqualFold(base, wantC):
			dest = &complemento
		default:
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, nil, err
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, nil, err
		}
		*dest = b
	}
	if geral == nil || complemento == nil {
		return nil, nil, fmt.Errorf("zip %d sem geral e complemento", ano)
	}
	return geral, complemento, nil
}

func baseName(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	if i := strings.LastIndex(name, "/"); i >= 0 {
		name = name[i+1:]
	}
	return name
}

func readCSV(body []byte) ([][]string, map[string]int, error) {
	text := decode(body)
	r := csv.NewReader(strings.NewReader(text))
	r.Comma = ';'
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	rows, err := r.ReadAll()
	if err != nil {
		return nil, nil, err
	}
	if len(rows) == 0 {
		return nil, nil, fmt.Errorf("csv vazio")
	}
	col := map[string]int{}
	for i, name := range rows[0] {
		col[strings.TrimSpace(name)] = i
	}
	return rows[1:], col, nil
}

func decode(b []byte) string {
	b = bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF})
	if utf8.Valid(b) {
		return string(b)
	}
	s, err := charmap.ISO8859_1.NewDecoder().String(string(b))
	if err != nil {
		return string(b)
	}
	return s
}

func cell(row []string, col map[string]int, name string) string {
	i, ok := col[name]
	if !ok || i < 0 || i >= len(row) {
		return ""
	}
	return row[i]
}

func atoi(s string) (int, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	if i := strings.IndexAny(s, ".,"); i >= 0 {
		s = s[:i]
	}
	n, err := strconv.Atoi(s)
	return n, err == nil
}

func parseData(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if len(s) >= 10 {
		s = s[:10]
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		t, err = time.Parse("02/01/2006", s)
		if err != nil {
			return time.Time{}, false
		}
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), true
}

func norm(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	r, ok := money.Parse(s)
	if !ok {
		return ""
	}
	return money.Format(r, 8, true)
}
