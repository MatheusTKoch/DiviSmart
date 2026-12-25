package tesouro

import (
	"os"
	"testing"
	"time"
)

func TestSelecionarCupomPeloNome(t *testing.T) {
	body := []byte(`{
		"result": {
			"metadata_modified": "2026-12-25T10:24:14.129764",
			"resources": [
				{"name": "Recompras do Tesouro Direto", "format": "CSV", "last_modified": "2026-12-25T10:24:29", "url": "https://exemplo/recompras.csv"},
				{"name": "Pagamento de Cupom de Juros do Tesouro Direto", "format": "CSV", "last_modified": "2026-12-25T10:24:14", "url": "https://exemplo/cupom.csv"},
				{"name": "Vencimentos do Tesouro Direto", "format": "CSV", "last_modified": "2026-12-25T10:24:51", "url": "https://exemplo/venc.csv"}
			]
		}
	}`)
	got, err := SelecionarCupom(body)
	if err != nil {
		t.Fatal(err)
	}
	if got.URL != "https://exemplo/cupom.csv" {
		t.Fatalf("%+v", got)
	}
}

func TestCupomTipoVencimentoCasaCatalogo(t *testing.T) {
	f, err := os.Open("testdata/cupom.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cupons, err := ParseCupons(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(cupons) != 3 {
		t.Fatalf("cupons %d", len(cupons))
	}
	catalogo := map[string]int{
		"Tesouro IPCA+ com Juros Semestrais 2035":     11,
		"Tesouro Prefixado com Juros Semestrais 2029": 22,
	}
	id, ok := CasarCatalogo(cupons[0], catalogo)
	if !ok || id != 11 {
		t.Fatalf("ipca %d %v nome=%s", id, ok, cupons[0].NomeCatalogo)
	}
	if cupons[0].ValorPagamento != "127.58" {
		t.Fatalf("pu %s", cupons[0].ValorPagamento)
	}
	if !cupons[0].DataResgate.Equal(time.Date(2026, 8, 15, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("resgate %s", cupons[0].DataResgate)
	}
	id, ok = CasarCatalogo(cupons[1], catalogo)
	if !ok || id != 22 || cupons[1].ValorPagamento != "48.81" {
		t.Fatalf("prefixado %+v id=%d ok=%v", cupons[1], id, ok)
	}
	if _, ok := CasarCatalogo(cupons[2], catalogo); ok {
		t.Fatal("selic sem juros não está no catálogo de teste")
	}
}
