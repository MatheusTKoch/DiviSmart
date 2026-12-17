package cvm

import (
	"math/big"
	"os"
	"testing"

	"divismart/backend/internal/money"
)

func TestInformeVersaoBolsaEYield(t *testing.T) {
	geral, err := os.ReadFile("testdata/geral.csv")
	if err != nil {
		t.Fatal(err)
	}
	comp, err := os.ReadFile("testdata/complemento.csv")
	if err != nil {
		t.Fatal(err)
	}
	infs, err := Parse(geral, comp)
	if err != nil {
		t.Fatal(err)
	}
	if len(infs) != 1 {
		t.Fatalf("%+v", infs)
	}
	inf := infs[0]
	if inf.ISIN != "BRHGLGCTF004" || inf.Nome != "FII HGLG" || inf.SegmentoAtuacao != "Logistica" {
		t.Fatalf("%+v", inf)
	}
	if inf.YieldMes != "-0.55" {
		t.Fatalf("yield %q", inf.YieldMes)
	}
	vp, ok := money.Parse(inf.ValorPatrimonial)
	if !ok || vp.Cmp(big.NewRat(80, 1)) != 0 {
		t.Fatalf("vp %q", inf.ValorPatrimonial)
	}
	campos := CamposPVP("100.00", inf)
	if campos["pvp"] != "1.25" {
		t.Fatalf("%v", campos)
	}
	if _, tem := campos["dividendyield"]; tem {
		t.Fatal("dividendyield foi preenchido")
	}
	if campos["datacompetencia"] != "2026-10-01" || campos["segmento"] != "FII HGLG" {
		t.Fatalf("%v", campos)
	}
}

func TestPVPNaoZeraSemVP(t *testing.T) {
	if CamposPVP("10.00", Informe{}) != nil {
		t.Fatal("sem VP nao deveria gerar update")
	}
}
