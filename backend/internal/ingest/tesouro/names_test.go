package tesouro

import (
	"errors"
	"testing"
	"time"
)

func TestNomesEIndexadores(t *testing.T) {
	casos := []struct {
		tipo string
		data string
		nome string
		idx  string
	}{
		{"Tesouro Selic", "01/03/2028", "Tesouro Selic 2028", "selic"},
		{"Tesouro Prefixado", "01/01/2028", "Tesouro Prefixado 2028", "prefixado"},
		{"Tesouro IPCA+", "15/05/2029", "Tesouro IPCA+ 2029", "ipca"},
		{"Tesouro IPCA+ com Juros Semestrais", "15/05/2035", "Tesouro IPCA+ com Juros Semestrais 2035", "ipca"},
		{"Tesouro Educa+", "15/12/2030", "Tesouro Educa+ 2026", "ipca"},
		{"Tesouro Renda+", "15/12/2049", "Tesouro Renda+ Aposentadoria Extra 2030", "ipca"},
		{"Tesouro IGPM+ com Juros Semestrais", "01/01/2031", "Tesouro IGPM+ com Juros Semestrais 2031", "igpm"},
	}
	for _, c := range casos {
		venc, err := time.Parse("02/01/2006", c.data)
		if err != nil {
			t.Fatal(err)
		}
		venc = time.Date(venc.Year(), venc.Month(), venc.Day(), 0, 0, 0, 0, time.UTC)
		if got := Nome(c.tipo, venc); got != c.nome {
			t.Fatalf("%s: %q", c.tipo, got)
		}
		idx := Indexador(c.tipo)
		if idx == nil || *idx != c.idx {
			t.Fatalf("%s indexador %v", c.tipo, idx)
		}
	}
	minimo, ok := MinimoPU("20.521,57")
	if !ok || minimo != "205.22" {
		t.Fatalf("minimo %q", minimo)
	}
	taxa, ok := Taxa("7,61")
	if !ok || taxa != "7.61" {
		t.Fatalf("taxa %q", taxa)
	}
}

func TestNomeDuplicadoNaoAbreTransacao(t *testing.T) {
	base := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	venc := time.Date(2028, 3, 1, 0, 0, 0, 0, time.UTC)
	linhas := []Linha{
		{Tipo: "Tesouro Selic", Vencimento: venc, DataBase: base, Taxa: "0,04", PU: "100,00"},
		{Tipo: "Tesouro Selic", Vencimento: venc, DataBase: base, Taxa: "0,05", PU: "101,00"},
	}
	called := false
	err := Aplicar(linhas, func(Lote) error {
		called = true
		return nil
	})
	if called {
		t.Fatal("transacao aberta")
	}
	var dup *ErroDuplicado
	if !errors.As(err, &dup) || dup.Nome != "Tesouro Selic 2028" {
		t.Fatal(err)
	}
}
