package scrape

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/text/unicode/norm"
)

type par struct {
	Ticker    string
	Descricao string
}

type dividendo struct {
	Data  string
	Valor float64
}

type indicadores struct {
	Preco *float64
	PL    *float64
	PVP   *float64
	DY    *float64
}

func parseTabelaPares(html string) ([]par, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, err
	}
	var out []par
	doc.Find("table").First().Find("tbody tr").Each(func(_ int, row *goquery.Selection) {
		ticker := strings.TrimSpace(row.Find("td:nth-child(1) a").Text())
		descricao := strings.TrimSpace(row.Find("td:nth-child(2)").Text())
		if ticker != "" && descricao != "" {
			out = append(out, par{Ticker: ticker, Descricao: descricao})
		}
	})
	return out, nil
}

func parseDividendosAcoes(html string) ([]dividendo, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, err
	}
	var out []dividendo
	doc.Find("#resultado tbody tr").Each(func(_ int, row *goquery.Selection) {
		if row.Find("th").Length() > 0 {
			return
		}
		data := formatarDataBR(strings.TrimSpace(row.Find("td:nth-child(4)").Text()))
		valor := parseNumeroBR(strings.TrimSpace(row.Find("td:nth-child(2)").Text()), true)
		if data != "" && valor != nil && *valor > 0 {
			out = append(out, dividendo{Data: data, Valor: *valor})
		}
	})
	return out, nil
}

func parseDividendosFii(html string) ([]dividendo, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, err
	}
	var out []dividendo
	doc.Find("table").First().Find("tbody tr").Each(func(_ int, row *goquery.Selection) {
		if row.Find("th").Length() > 0 {
			return
		}
		data := formatarDataBR(strings.TrimSpace(row.Find("td:nth-child(3)").Text()))
		// String.replace(".", "") in the Node scraper removes only the first dot.
		raw := strings.TrimSpace(row.Find("td:nth-child(4)").Text())
		raw = strings.Replace(raw, ".", "", 1)
		raw = strings.ReplaceAll(raw, ",", ".")
		valor, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
		if data != "" && raw != "" && err == nil {
			out = append(out, dividendo{Data: data, Valor: valor})
		}
	})
	return out, nil
}

func parseIndicadores(html string) (indicadores, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return indicadores{}, err
	}
	cotacao := extrairValor(doc, "cotacao")
	if cotacao == "" {
		cotacao = strings.TrimSpace(doc.Find("td.label.destaque").NextFiltered("td.data.destaque").Text())
	}
	dy := extrairValor(doc, "div. yield")
	if dy == "" {
		dy = extrairValor(doc, "div yield")
	}
	if dy == "" {
		dy = extrairValor(doc, "div.yield")
	}
	return indicadores{
		Preco: parseNumeroBR(cotacao, true),
		PL:    parseNumeroBR(extrairValor(doc, "p/l"), true),
		PVP:   parseNumeroBR(extrairValor(doc, "p/vp"), true),
		DY:    parseNumeroBR(dy, true),
	}, nil
}

func extrairValor(doc *goquery.Document, rotulo string) string {
	alvo := normalizarTexto(rotulo)
	found := ""
	doc.Find("td.label").EachWithBreak(func(_ int, label *goquery.Selection) bool {
		clone := label.Clone()
		clone.Find(".help").Remove()
		texto := normalizarTexto(clone.Text())
		if texto == alvo || strings.Contains(texto, alvo) {
			valor := label.NextFiltered("td")
			if valor.Length() > 0 {
				found = strings.TrimSpace(valor.Find("span.txt").Text())
				if found == "" {
					found = strings.TrimSpace(valor.Text())
				}
				if found != "" {
					return false
				}
			}
		}
		return true
	})
	return found
}

func parseNumeroBR(val string, dropAllDots bool) *float64 {
	val = strings.TrimSpace(val)
	if val == "" {
		return nil
	}
	limpo := val
	if dropAllDots {
		limpo = strings.ReplaceAll(limpo, ".", "")
	}
	limpo = strings.ReplaceAll(limpo, ",", ".")
	limpo = strings.ReplaceAll(limpo, "%", "")
	limpo = strings.TrimSpace(limpo)
	n, err := strconv.ParseFloat(limpo, 64)
	if err != nil {
		return nil
	}
	return &n
}

func limparMoeda(valor string) float64 {
	if strings.TrimSpace(valor) == "" {
		return 0
	}
	n := parseNumeroBR(strings.ReplaceAll(valor, "R$", ""), true)
	if n == nil {
		return 0
	}
	return *n
}

func formatarDataBR(data string) string {
	if len(data) != 10 || data[2] != '/' || data[5] != '/' {
		return ""
	}
	for i, r := range data {
		if i == 2 || i == 5 {
			continue
		}
		if r < '0' || r > '9' {
			return ""
		}
	}
	return data[6:10] + "-" + data[3:5] + "-" + data[0:2]
}

func normalizarTexto(txt string) string {
	txt = strings.ToLower(strings.Join(strings.Fields(txt), " "))
	txt = norm.NFD.String(txt)
	var b strings.Builder
	for _, r := range txt {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

type tituloCSV struct {
	Descricao  string
	Minimo     float64
	Vencimento string
	Codigo     *string
}

func parseTesouroCSV(conteudo string) []tituloCSV {
	linhas := strings.Split(strings.ReplaceAll(conteudo, "\r\n", "\n"), "\n")
	var out []tituloCSV
	for i, linha := range linhas {
		if i == 0 || strings.TrimSpace(linha) == "" {
			continue
		}
		colunas := strings.Split(linha, ";")
		if len(colunas) < 5 {
			continue
		}
		item := tituloCSV{
			Descricao:  strings.TrimSpace(colunas[0]),
			Minimo:     limparMoeda(colunas[2]),
			Vencimento: formatarDataBR(strings.TrimSpace(colunas[4])),
		}
		if len(colunas) > 5 {
			codigo := strings.TrimSpace(colunas[5])
			if codigo != "" {
				item.Codigo = &codigo
			}
		}
		out = append(out, item)
	}
	return out
}
