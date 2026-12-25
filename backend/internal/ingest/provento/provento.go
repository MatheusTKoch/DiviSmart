package provento

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"divismart/backend/internal/money"
)

const (
	StatusPago     = "pago"
	StatusPrevisto = "previsto"
)

// Linha é um provento já normalizado para um ticker do catálogo.
type Linha struct {
	Ticker        string
	ISIN          string
	DataPagamento time.Time
	DataCom       *time.Time
	TipoProvento  string
	Valor         string
	Status        string
}

// Bruto é um item cashDividends da B3, ainda sem ticker.
type Bruto struct {
	ISIN          string
	AssetIssued   string
	PaymentDate   string
	Rate          string
	LastDatePrior string
	Label         string
}

type companyPayload struct {
	IssuingCompany string `json:"issuingCompany"`
	Language       string `json:"language"`
}

type fundPayload struct {
	IdentifierFund string `json:"identifierFund"`
	TypeFund       int    `json:"typeFund"`
}

type supplement struct {
	CashDividends []brutoJSON `json:"cashDividends"`
}

type brutoJSON struct {
	AssetIssued   string `json:"assetIssued"`
	PaymentDate   string `json:"paymentDate"`
	Rate          string `json:"rate"`
	LastDatePrior string `json:"lastDatePrior"`
	Label         string `json:"label"`
	ISINCode      string `json:"isinCode"`
}

// CompanyURL monta o GET da B3 com o JSON em Base64 padrão.
func CompanyURL(base, issuingCompany string) (string, error) {
	raw, err := json.Marshal(companyPayload{IssuingCompany: issuingCompany, Language: "pt-br"})
	if err != nil {
		return "", err
	}
	return supplementURL(base, raw), nil
}

// FundURL monta o GET de FII. typeFund permanece 7, como no endpoint verificado.
func FundURL(base, identifierFund string) (string, error) {
	raw, err := json.Marshal(fundPayload{IdentifierFund: identifierFund, TypeFund: 7})
	if err != nil {
		return "", err
	}
	return supplementURL(base, raw), nil
}

func supplementURL(base string, payload []byte) string {
	enc := base64.StdEncoding.EncodeToString(payload)
	return strings.TrimRight(base, "/") + "/" + url.PathEscape(enc)
}

// IssuingCompany é a raiz de 4 letras do ticker (PETR4 -> PETR).
func IssuingCompany(ticker string) string {
	ticker = strings.ToUpper(strings.TrimSpace(ticker))
	if len(ticker) < 4 {
		return ticker
	}
	return ticker[:4]
}

// IdentifierFund é a raiz de 4 letras do ticker de FII (HGLG11 e MXRF12 -> MXRF/HGLG).
func IdentifierFund(ticker string) string {
	return IssuingCompany(ticker)
}

// ParseCompany lê GetListedSupplementCompany. A B3 devolve um array com a companhia.
// Corpo vazio significa companhia sem suplemento, não JSON inválido.
func ParseCompany(body []byte) ([]Bruto, error) {
	body = unwrapJSON(body)
	if len(body) == 0 {
		return nil, nil
	}
	var list []supplement
	if err := json.Unmarshal(body, &list); err == nil {
		return flatten(list), nil
	}
	var one supplement
	if err := json.Unmarshal(body, &one); err != nil {
		return nil, err
	}
	return flatten([]supplement{one}), nil
}

// ParseFund lê GetListedSupplementFunds. Corpo vazio significa fundo sem suplemento.
func ParseFund(body []byte) ([]Bruto, error) {
	body = unwrapJSON(body)
	if len(body) == 0 {
		return nil, nil
	}
	var one supplement
	if err := json.Unmarshal(body, &one); err != nil {
		return nil, err
	}
	return flatten([]supplement{one}), nil
}

func unwrapJSON(body []byte) []byte {
	trim := strings.TrimSpace(string(body))
	if trim == "" {
		return nil
	}
	if len(trim) >= 2 && trim[0] == '"' {
		var inner string
		if err := json.Unmarshal([]byte(trim), &inner); err == nil {
			return []byte(strings.TrimSpace(inner))
		}
	}
	return []byte(trim)
}

func flatten(items []supplement) []Bruto {
	var out []Bruto
	for _, item := range items {
		for _, row := range item.CashDividends {
			isin := strings.TrimSpace(row.ISINCode)
			if isin == "" {
				isin = strings.TrimSpace(row.AssetIssued)
			}
			out = append(out, Bruto{
				ISIN:          strings.ToUpper(isin),
				AssetIssued:   strings.ToUpper(strings.TrimSpace(row.AssetIssued)),
				PaymentDate:   strings.TrimSpace(row.PaymentDate),
				Rate:          strings.TrimSpace(row.Rate),
				LastDatePrior: strings.TrimSpace(row.LastDatePrior),
				Label:         strings.TrimSpace(row.Label),
			})
		}
	}
	return out
}

// CotaISIN mantém só ISIN de cota. Recibos como BRHGLGR26M17 ficam de fora.
func CotaISIN(isin string) bool {
	return strings.Contains(strings.ToUpper(strings.TrimSpace(isin)), "CTF")
}

// FiltrarCotas descarta recibos e, se o catálogo tiver ISIN, casa com ele.
func FiltrarCotas(rows []Bruto, catalogISIN string) []Bruto {
	catalogISIN = strings.ToUpper(strings.TrimSpace(catalogISIN))
	var out []Bruto
	for _, row := range rows {
		isin := rowISIN(row)
		if !CotaISIN(isin) {
			continue
		}
		if catalogISIN != "" && isin != catalogISIN && row.AssetIssued != catalogISIN {
			continue
		}
		out = append(out, row)
	}
	return out
}

// FiltrarAcao casa o ticker com o ISIN do catálogo. Sem ISIN, usa a classe 3/4
// quando o ticker a informa; com um único ticker na raiz, aceita o lote da companhia.
func FiltrarAcao(rows []Bruto, ticker, catalogISIN string, tickersNaRaiz int) []Bruto {
	catalogISIN = strings.ToUpper(strings.TrimSpace(catalogISIN))
	ticker = strings.ToUpper(strings.TrimSpace(ticker))
	var out []Bruto
	for _, row := range rows {
		isin := rowISIN(row)
		if catalogISIN != "" {
			if isin == catalogISIN || row.AssetIssued == catalogISIN {
				out = append(out, row)
			}
			continue
		}
		if classeCombina(ticker, isin) {
			out = append(out, row)
			continue
		}
		if tickersNaRaiz == 1 && !temClasseConhecida(ticker) {
			out = append(out, row)
		}
	}
	return out
}

func rowISIN(row Bruto) string {
	if row.ISIN != "" {
		return row.ISIN
	}
	return row.AssetIssued
}

func temClasseConhecida(ticker string) bool {
	return strings.HasSuffix(ticker, "3") || strings.HasSuffix(ticker, "4")
}

func classeCombina(ticker, isin string) bool {
	switch {
	case strings.HasSuffix(ticker, "3"):
		return strings.Contains(isin, "NOR")
	case strings.HasSuffix(ticker, "4"):
		return strings.Contains(isin, "NPR")
	default:
		return false
	}
}

// TipoProvento mapeia o label da B3. Label desconhecido fica trimado.
func TipoProvento(label string) string {
	raw := strings.TrimSpace(label)
	key := strings.ToUpper(stripAccents(raw))
	switch key {
	case "DIVIDENDO":
		return "Dividendo"
	case "JRS CAP PROPRIO":
		return "JCP"
	case "RENDIMENTO":
		return "Rendimento"
	case "AMORTIZACAO":
		return "Amortização"
	default:
		return raw
	}
}

func stripAccents(s string) string {
	replacer := strings.NewReplacer(
		"Á", "A", "À", "A", "Ã", "A", "Â", "A",
		"É", "E", "Ê", "E",
		"Í", "I",
		"Ó", "O", "Ô", "O", "Õ", "O",
		"Ú", "U",
		"Ç", "C",
	)
	return replacer.Replace(strings.ToUpper(s))
}

// ValorArredondado aplica money.Round(..., 2) e devolve duas casas.
func ValorArredondado(rate string) (string, bool) {
	r, ok := money.Parse(rate)
	if !ok || r.Sign() <= 0 {
		return "", false
	}
	return money.Format(money.Round(r, 2), 2, false), true
}

// Status grava previsto quando datapagamento é depois de hoje.
func Status(pagamento, hoje time.Time) string {
	if dateOnly(pagamento).After(dateOnly(hoje)) {
		return StatusPrevisto
	}
	return StatusPago
}

// Normalizar converte um bruto B3 em linha gravável.
func Normalizar(ticker string, row Bruto, hoje time.Time) (Linha, bool) {
	pag, ok := ParseDataBR(row.PaymentDate)
	if !ok {
		return Linha{}, false
	}
	valor, ok := ValorArredondado(row.Rate)
	if !ok {
		return Linha{}, false
	}
	tipo := TipoProvento(row.Label)
	if tipo == "" {
		return Linha{}, false
	}
	linha := Linha{
		Ticker:        ticker,
		ISIN:          rowISIN(row),
		DataPagamento: pag,
		TipoProvento:  tipo,
		Valor:         valor,
		Status:        Status(pag, hoje),
	}
	if com, ok := ParseDataBR(row.LastDatePrior); ok {
		linha.DataCom = &com
	}
	return linha, true
}

// ParseDataBR lê DD/MM/YYYY.
func ParseDataBR(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	t, err := time.Parse("02/01/2006", s)
	if err != nil {
		return time.Time{}, false
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), true
}

func dateOnly(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// ChaveUnica é ativo + datapagamento + tipoprovento.
func ChaveUnica(asset any, pagamento time.Time, tipo string) string {
	return fmt.Sprintf("%v|%s|%s", asset, dateOnly(pagamento).Format("2006-01-02"), strings.TrimSpace(tipo))
}

// Dedup mantém a última linha de cada chave única.
func Dedup(rows []Linha) []Linha {
	idx := map[string]int{}
	var out []Linha
	for _, row := range rows {
		key := ChaveUnica(row.Ticker, row.DataPagamento, row.TipoProvento)
		if i, ok := idx[key]; ok {
			out[i] = row
			continue
		}
		idx[key] = len(out)
		out = append(out, row)
	}
	return out
}

// RootTickers agrupa tickers pela raiz de 4 letras.
func RootTickers(tickers []string) map[string][]string {
	out := map[string][]string{}
	for _, ticker := range tickers {
		root := IssuingCompany(ticker)
		if root == "" {
			continue
		}
		out[root] = append(out[root], strings.ToUpper(strings.TrimSpace(ticker)))
	}
	return out
}

// FundTickers agrupa tickers de FII pelo identifierFund.
func FundTickers(tickers []string) map[string][]string {
	out := map[string][]string{}
	for _, ticker := range tickers {
		id := IdentifierFund(ticker)
		if id == "" {
			continue
		}
		out[id] = append(out[id], strings.ToUpper(strings.TrimSpace(ticker)))
	}
	return out
}
