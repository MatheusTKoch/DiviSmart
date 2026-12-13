package pdf

import "testing"

func TestFormatBRL(t *testing.T) {
	if got := FormatBRL(10); got != "R$\u00a010,00" {
		t.Fatalf("got %q", got)
	}
	if got := FormatBRL(1234.5); got != "R$\u00a01.234,50" {
		t.Fatalf("got %q", got)
	}
	if got := FormatBRL(-1); got != "-R$\u00a01,00" {
		t.Fatalf("got %q", got)
	}
}

func TestRenderResumo(t *testing.T) {
	raw, err := Render(Data{
		NomeCarteira: "Conservadora",
		DataInicial:  "2024-01-01",
		DataFinal:    "2024-12-31",
		Tipo:         "pdf_resumo",
		Acoes:        []Item{{Ticker: "PETR4", Descricao: "Petrobras", Quantidade: "10", ValorInvestido: 100}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) < 4 || string(raw[:4]) != "%PDF" {
		t.Fatalf("not a pdf, len=%d", len(raw))
	}
}
