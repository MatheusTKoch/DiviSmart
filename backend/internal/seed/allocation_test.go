package seed

import (
	"math"
	"testing"
)

func sampleCatalogo() Catalogo {
	return Catalogo{
		Acoes: []Acao{
			{AcaoID: 1, Ticker: "AAAA3", DividendYield: fptr(12), Beta: fptr(0.4), PrecoAtual: fptr(10)},
			{AcaoID: 2, Ticker: "BBBB3", DividendYield: fptr(8), Beta: fptr(0.8), PrecoAtual: fptr(20)},
			{AcaoID: 3, Ticker: "CCCC3", DividendYield: fptr(4), Beta: fptr(1.1), PrecoAtual: fptr(30)},
			{AcaoID: 4, Ticker: "DDDD3", DividendYield: fptr(1), Beta: fptr(1.8), PrecoAtual: fptr(40)},
		},
		Fiis: []Fii{
			{FundoImobiliarioID: 1, Ticker: "AAAA11", DividendYield: fptr(13), PrecoAtual: fptr(100)},
			{FundoImobiliarioID: 2, Ticker: "BBBB11", DividendYield: fptr(9), PrecoAtual: fptr(90)},
			{FundoImobiliarioID: 3, Ticker: "CCCC11", DividendYield: fptr(6), PrecoAtual: fptr(80)},
			{FundoImobiliarioID: 4, Ticker: "DDDD11", DividendYield: fptr(2), PrecoAtual: fptr(70)},
		},
		Tesouros: []Tesouro{
			{TesouroID: 1, Descricao: "Tesouro Selic 2028", InvestimentoMinimo: fptr(180.48), Vencimento: "2028-03-01"},
			{TesouroID: 2, Descricao: "Tesouro IPCA+ 2040", InvestimentoMinimo: fptr(16.71), Vencimento: "2040-08-15"},
			{TesouroID: 3, Descricao: "Tesouro Prefixado 2032", InvestimentoMinimo: fptr(4.62), Vencimento: "2032-01-01"},
		},
	}
}

func TestClassificarTesouro(t *testing.T) {
	if ClassificarTesouro("Tesouro Selic 2028") != "selic" ||
		ClassificarTesouro("Tesouro IPCA+ 2040") != "ipca" ||
		ClassificarTesouro("Tesouro Prefixado 2032") != "prefixado" ||
		ClassificarTesouro("Tesouro Renda+") != "outro" {
		t.Fatal("classificação inesperada")
	}
}

func TestDividirValor(t *testing.T) {
	got := DividirValor(100, 3)
	if len(got) != 3 || got[0] != 33.34 || got[1] != 33.33 || got[2] != 33.33 {
		t.Fatalf("%v", got)
	}
}

func TestValoresSomamCapital(t *testing.T) {
	for _, perfil := range PerfisDemo {
		valores := ValoresPorClasse(CapitalDemo, perfil)
		total := valores.Tesouro + valores.Fii + valores.Acoes
		if total != CapitalDemo {
			t.Fatalf("%s total %v", perfil.Chave, total)
		}
	}
}

func TestEscolhasPorPerfil(t *testing.T) {
	c := sampleCatalogo()
	tesouro := EscolherTesouros(c.Tesouros, "conservadora", 2)
	if tesouro[0].Descricao != "Tesouro Selic 2028" || tesouro[1].Descricao != "Tesouro IPCA+ 2040" {
		t.Fatalf("conservadora tesouro %#v", tesouro)
	}
	arrojado := EscolherTesouros(c.Tesouros, "arrojada", 1)
	if arrojado[0].Descricao != "Tesouro Prefixado 2032" {
		t.Fatalf("arrojada tesouro %#v", arrojado)
	}
	acoes := EscolherAcoes(c.Acoes, "conservadora", 2)
	if acoes[0].Ticker != "AAAA3" || acoes[1].Ticker != "BBBB3" {
		t.Fatalf("conservadora ações %#v", acoes)
	}
	altas := EscolherAcoes(c.Acoes, "arrojada", 2)
	if altas[0].Ticker != "DDDD3" || altas[1].Ticker != "CCCC3" {
		t.Fatalf("arrojada ações %#v", altas)
	}
}

func TestMontarConservadora(t *testing.T) {
	carteira, err := MontarCarteira(PerfisDemo[0], sampleCatalogo(), CapitalDemo)
	if err != nil {
		t.Fatal(err)
	}
	if carteira.Valores.Tesouro != 7000 || carteira.Valores.Fii != 2000 || carteira.Valores.Acoes != 1000 {
		t.Fatalf("valores %#v", carteira.Valores)
	}
	if math.Abs(QuantidadeTesouro(3500, fptr(180.48))-0.194) > 0.0005 {
		t.Fatalf("quantidade %v", QuantidadeTesouro(3500, fptr(180.48)))
	}
	var soma float64
	for _, item := range carteira.Acoes {
		soma += item.ValorInvestido
	}
	if soma != 1000 {
		t.Fatalf("ações %v", soma)
	}
}

func TestCatalogoVazio(t *testing.T) {
	faltando := CatalogoInsuficiente(Catalogo{Fiis: []Fii{{}}, Tesouros: []Tesouro{{}}})
	if len(faltando) != 1 || faltando[0] != "ações" {
		t.Fatalf("%v", faltando)
	}
	if _, err := MontarCarteira(PerfisDemo[0], Catalogo{}, CapitalDemo); err == nil {
		t.Fatal("esperava erro")
	}
}
