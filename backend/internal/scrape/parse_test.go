package scrape

import "testing"

func TestParseTabelaPares(t *testing.T) {
	html := `<table><tbody>
		<tr><td><a>PETR4</a></td><td>Petrobras</td></tr>
		<tr><td><a></a></td><td>sem ticker</td></tr>
	</tbody></table>`
	got, err := parseTabelaPares(html)
	if err != nil || len(got) != 1 || got[0].Ticker != "PETR4" || got[0].Descricao != "Petrobras" {
		t.Fatalf("%v %v", got, err)
	}
}

func TestParseDividendosAcoes(t *testing.T) {
	html := `<table id="resultado"><tbody>
		<tr><th>h</th></tr>
		<tr><td></td><td>1.234,50</td><td></td><td>01/02/2024</td></tr>
		<tr><td></td><td>0,00</td><td></td><td>01/03/2024</td></tr>
	</tbody></table>`
	got, err := parseDividendosAcoes(html)
	if err != nil || len(got) != 1 || got[0].Data != "2024-02-01" || got[0].Valor != 1234.50 {
		t.Fatalf("%v %v", got, err)
	}
}

func TestParseIndicadores(t *testing.T) {
	html := `<table>
		<tr><td class="label destaque">Cotação<span class="help">?</span></td><td class="data destaque"><span class="txt">38,50</span></td></tr>
		<tr><td class="label">P/L</td><td><span class="txt">6,20</span></td></tr>
		<tr><td class="label">P/VP</td><td><span class="txt">1,10</span></td></tr>
		<tr><td class="label">Div. Yield</td><td><span class="txt">8,5%</span></td></tr>
	</table>`
	got, err := parseIndicadores(html)
	if err != nil || got.Preco == nil || *got.Preco != 38.5 || got.DY == nil || *got.DY != 8.5 {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestParseTesouroCSV(t *testing.T) {
	csv := "titulo;x;min;y;venc\nTesouro Selic 2029;a;R$ 150,00;b;01/03/2029\n"
	got := parseTesouroCSV(csv)
	if len(got) != 1 || got[0].Descricao != "Tesouro Selic 2029" || got[0].Minimo != 150 || got[0].Vencimento != "2029-03-01" || got[0].Codigo != nil {
		t.Fatalf("%+v", got)
	}
}

func TestNormalizarTexto(t *testing.T) {
	if normalizarTexto("  Cotação\n ") != "cotacao" {
		t.Fatal(normalizarTexto("  Cotação\n "))
	}
}
