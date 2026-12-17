package b3

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"

	"divismart/backend/internal/ingest/httpx"
	"divismart/backend/internal/money"
)

// ErrNaoFinal indica arquivo de negócios que não está Final.
var ErrNaoFinal = errors.New("arquivo de negocios sem status Final")

// Negocio é uma linha CASH com último preço.
type Negocio struct {
	Ticker string
	ISIN   string
	Cents  int64
}

// ParseTrade lê o CSV de negócios. A primeira linha não vazia precisa conter Final.
func ParseTrade(body []byte, dia time.Time) (map[string]Negocio, error) {
	body = bytes.TrimPrefix(body, []byte{0xEF, 0xBB, 0xBF})
	text := strings.ReplaceAll(string(body), "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	var first string
	var rest []string
	for _, ln := range strings.Split(text, "\n") {
		if strings.TrimSpace(ln) == "" {
			continue
		}
		if first == "" {
			first = ln
			continue
		}
		rest = append(rest, ln)
	}
	if first == "" || !strings.Contains(first, "Final") {
		return nil, ErrNaoFinal
	}
	r := csv.NewReader(strings.NewReader(strings.Join(rest, "\n")))
	r.Comma = ';'
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	rows, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, errors.New("csv de negocios sem cabecalho")
	}
	idx := map[string]int{}
	for i, col := range rows[0] {
		idx[strings.TrimSpace(col)] = i
	}
	for _, need := range []string{"RptDt", "TckrSymb", "ISIN", "SgmtNm", "LastPric"} {
		if _, ok := idx[need]; !ok {
			return nil, errors.New("coluna ausente: " + need)
		}
	}
	want := dia.UTC().Format("2006-01-02")
	out := map[string]Negocio{}
	for _, row := range rows[1:] {
		if field(row, idx["SgmtNm"]) != "CASH" {
			continue
		}
		rpt := field(row, idx["RptDt"])
		if len(rpt) >= 10 {
			rpt = rpt[:10]
		}
		if rpt != want {
			continue
		}
		ticker := strings.TrimSpace(field(row, idx["TckrSymb"]))
		if !tickerValido(ticker) {
			continue
		}
		preco := field(row, idx["LastPric"])
		if strings.TrimSpace(preco) == "" {
			continue
		}
		cents, ok := money.Cents(preco)
		if !ok || cents <= 0 {
			continue
		}
		if _, exists := out[ticker]; exists {
			continue
		}
		out[ticker] = Negocio{
			Ticker: ticker,
			ISIN:   strings.ToUpper(strings.TrimSpace(field(row, idx["ISIN"]))),
			Cents:  cents,
		}
	}
	return out, nil
}

func field(row []string, i int) string {
	if i < 0 || i >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[i])
}

// Preco escolhe LastPric e, na falta, o PREULT. Diferença acima de um centavo é divergência.
func Preco(lastOK bool, last int64, preOK bool, pre int64) (cents int64, ok, diverge bool) {
	if lastOK && last > 0 {
		if preOK && pre > 0 && abs64(last-pre) > 1 {
			return last, true, true
		}
		return last, true, false
	}
	if preOK && pre > 0 {
		return pre, true, false
	}
	return 0, false, false
}

func abs64(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

// BaixarArquivo pede o token e baixa o CSV consolidado. HTTP 400 não é retentado pelo cliente.
func BaixarArquivo(ctx context.Context, client *httpx.Client, base, fileName string, dia time.Time, max int64) ([]byte, error) {
	base = strings.TrimRight(base, "/")
	tokenURL := base + "/api/download/requestname?fileName=" + url.QueryEscape(fileName) + "&date=" + dia.Format("2006-01-02")
	tok, err := client.Get(ctx, httpx.Request{
		URL:      tokenURL,
		MaxBytes: 1 << 20,
		Cache:    false,
	})
	if err != nil {
		return nil, err
	}
	token, err := parseToken(tok.Body)
	if err != nil {
		return nil, err
	}
	fonte := "b3_trade"
	if fileName == "InstrumentsConsolidated" {
		fonte = "b3_instruments"
	}
	fileURL := base + "/api/download/?token=" + url.QueryEscape(token)
	arq, err := client.Get(ctx, httpx.Request{
		URL:      fileURL,
		Fonte:    fonte,
		Chave:    fileName + "-" + dia.Format("2006-01-02"),
		MaxBytes: max,
		Cache:    true,
	})
	if err != nil {
		return nil, err
	}
	return arq.Body, nil
}

func parseToken(body []byte) (string, error) {
	body = bytes.TrimSpace(body)
	body = bytes.TrimPrefix(body, []byte{0xEF, 0xBB, 0xBF})
	if len(body) == 0 {
		return "", errors.New("token vazio")
	}
	if json.Valid(body) {
		var asString string
		if err := json.Unmarshal(body, &asString); err == nil && strings.TrimSpace(asString) != "" {
			return strings.TrimSpace(asString), nil
		}
		var obj struct {
			Token string `json:"token"`
		}
		if err := json.Unmarshal(body, &obj); err == nil && strings.TrimSpace(obj.Token) != "" {
			return strings.TrimSpace(obj.Token), nil
		}
	}
	raw := strings.Trim(string(body), `"'`)
	if raw != "" && !strings.ContainsAny(raw, " \n\r\t{}") {
		return raw, nil
	}
	return "", errors.New("token ausente")
}

// CotahistDailyURL é o ZIP do pregão. 16/12/2026 → COTAHIST_D16122026.ZIP.
func CotahistDailyURL(base string, dia time.Time) string {
	return strings.TrimRight(base, "/") + "/COTAHIST_D" + dia.Format("02012006") + ".ZIP"
}

// CotahistAnualURL é o ZIP do ano.
func CotahistAnualURL(base string, ano int) string {
	return strings.TrimRight(base, "/") + "/COTAHIST_A" + itoa(ano) + ".ZIP"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [16]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
