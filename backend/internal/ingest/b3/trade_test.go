package b3

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func TestTradeFixture(t *testing.T) {
	body, err := os.ReadFile("testdata/trade_2026-12-16.csv")
	if err != nil {
		t.Fatal(err)
	}
	dia := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	extra := string(body) + "2026-12-16;VALE3;BRVALEACNOR0;FRA;70,00;71,00;70,50;70,10;;;;1;1;1\n" +
		"2026-12-15;ITUB4;BRITUBACNPR1;CASH;30,00;31,00;30,50;30,10;;;;1;1;1\n"
	got, err := ParseTrade([]byte(extra), dia)
	if err != nil {
		t.Fatal(err)
	}
	petr, ok := got["PETR4"]
	if !ok || petr.Cents != 3891 || petr.ISIN != "BRPETRACNPR6" || FormatPreco(petr.Cents) != "38.91" {
		t.Fatalf("%+v", petr)
	}
	hglg, ok := got["HGLG11"]
	if !ok || hglg.Cents != 14100 || hglg.ISIN != "BRHGLGCTF004" || FormatPreco(hglg.Cents) != "141.00" {
		t.Fatalf("%+v", hglg)
	}
	if _, ok := got["VALE3"]; ok {
		t.Fatal("linha fora de CASH entrou")
	}
	if _, ok := got["ITUB4"]; ok {
		t.Fatal("data diferente entrou")
	}
}

func TestTradeRecusaSemFinal(t *testing.T) {
	body, err := os.ReadFile("testdata/trade_2026-12-16.csv")
	if err != nil {
		t.Fatal(err)
	}
	trocado := []byte(strings.Replace(string(body), "Final", "Preliminar", 1))
	dia := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	_, err = ParseTrade(trocado, dia)
	if !errors.Is(err, ErrNaoFinal) {
		t.Fatal(err)
	}
}
