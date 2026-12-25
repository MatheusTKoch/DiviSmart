package b3

import (
	"bytes"
	"encoding/csv"
	"io"
	"log"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

// Instrumento é uma linha do cadastro consolidado.
type Instrumento struct {
	Ticker string
	CrpnNm string
	ISIN   string
}

// ParseInstrumentos pula o preâmbulo até a linha que contém TckrSymb.
func ParseInstrumentos(r io.Reader) ([]Instrumento, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	text := strings.ReplaceAll(decodeInstrumentos(raw), "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	lines := strings.Split(text, "\n")
	start := -1
	for i, ln := range lines {
		if strings.Contains(ln, "TckrSymb") {
			start = i
			break
		}
	}
	if start < 0 {
		return nil, io.EOF
	}
	header := lines[start]
	comma := ';'
	if strings.Count(header, ",") > strings.Count(header, ";") {
		comma = ','
	}
	reader := csv.NewReader(strings.NewReader(strings.Join(lines[start:], "\n")))
	reader.Comma = comma
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, io.EOF
	}
	col := map[string]int{}
	for i, name := range rows[0] {
		col[strings.TrimSpace(name)] = i
	}
	tIdx, okT := col["TckrSymb"]
	nIdx, okN := col["CrpnNm"]
	iIdx, okI := col["ISIN"]
	if !okT {
		return nil, io.EOF
	}
	var out []Instrumento
	for _, row := range rows[1:] {
		ticker := strings.TrimSpace(cell(row, tIdx))
		if ticker == "" {
			continue
		}
		item := Instrumento{Ticker: strings.ToUpper(ticker)}
		if okN {
			item.CrpnNm = strings.TrimSpace(cell(row, nIdx))
		}
		if okI {
			item.ISIN = strings.ToUpper(strings.TrimSpace(cell(row, iIdx)))
		}
		out = append(out, item)
	}
	return out, nil
}

func cell(row []string, i int) string {
	if i < 0 || i >= len(row) {
		return ""
	}
	return row[i]
}

// decodeInstrumentos lê o CSV da B3 em Latin-1 quando o arquivo não é UTF-8.
func decodeInstrumentos(raw []byte) string {
	if utf8.Valid(raw) {
		return string(raw)
	}
	s, err := charmap.ISO8859_1.NewDecoder().String(string(raw))
	if err != nil {
		return string(raw)
	}
	return s
}

// MapaISIN fica com um ticker por ISIN. Vários tickers: só entra o único
// que termina em 11 e tem até 6 caracteres. Empate não escolhe.
func MapaISIN(items []Instrumento) map[string]string {
	grupos := map[string][]string{}
	for _, it := range items {
		isin := strings.ToUpper(strings.TrimSpace(it.ISIN))
		ticker := strings.ToUpper(strings.TrimSpace(it.Ticker))
		if isin == "" || !tickerValido(ticker) {
			continue
		}
		if !contains(grupos[isin], ticker) {
			grupos[isin] = append(grupos[isin], ticker)
		}
	}
	out := map[string]string{}
	for isin, tickers := range grupos {
		if len(tickers) == 1 {
			out[isin] = tickers[0]
			continue
		}
		var cands []string
		for _, t := range tickers {
			if len(t) <= 6 && strings.HasSuffix(t, "11") {
				cands = append(cands, t)
			}
		}
		if len(cands) == 1 {
			out[isin] = cands[0]
			continue
		}
		log.Printf("isin %s empate entre tickers; não escolhido", isin)
	}
	return out
}

func contains(list []string, v string) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

// Nomes devolve CrpnNm dos tickers já lidos.
func Nomes(items []Instrumento) map[string]string {
	out := map[string]string{}
	for _, it := range items {
		ticker := strings.ToUpper(strings.TrimSpace(it.Ticker))
		nome := strings.TrimSpace(it.CrpnNm)
		if tickerValido(ticker) && nome != "" {
			out[ticker] = nome
		}
	}
	return out
}
