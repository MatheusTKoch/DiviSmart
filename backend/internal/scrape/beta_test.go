package scrape

import (
	"math"
	"testing"
)

func TestCalcularRetornos(t *testing.T) {
	got := calcularRetornosDiarios([]float64{100, 110, 99})
	if len(got) != 2 || math.Abs(got[0]-0.1) > 1e-9 || math.Abs(got[1]+0.1) > 1e-9 {
		t.Fatalf("%v", got)
	}
	if len(calcularRetornosDiarios(nil)) != 0 || len(calcularRetornosDiarios([]float64{42})) != 0 {
		t.Fatal("esperava lista vazia")
	}
}

func TestCalcularBeta(t *testing.T) {
	beta := calcularBeta([]float64{0.02, -0.01, 0.03, 0.01}, []float64{0.01, -0.005, 0.015, 0.005})
	if beta == nil || math.Abs(*beta-2) > 1e-5 {
		t.Fatalf("%v", beta)
	}
	if calcularBeta([]float64{0.01}, []float64{0.02}) != nil {
		t.Fatal("série curta")
	}
	if calcularBeta([]float64{0.01, 0.02, 0.03}, []float64{0, 0, 0}) != nil {
		t.Fatal("variância zero")
	}
	curto := calcularBeta([]float64{0.02, -0.01}, []float64{0.01, -0.005, 0.1})
	par := calcularBeta([]float64{0.02, -0.01}, []float64{0.01, -0.005})
	if curto == nil || par == nil || math.Abs(*curto-*par) > 1e-10 {
		t.Fatalf("%v %v", curto, par)
	}
}
