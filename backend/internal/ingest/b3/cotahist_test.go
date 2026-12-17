package b3

import (
	"bytes"
	"os"
	"testing"
	"time"
)

func TestCotahistFixture(t *testing.T) {
	body, err := os.ReadFile("testdata/cotahist_petr4_hglg11.txt")
	if err != nil {
		t.Fatal(err)
	}
	dia := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	got, err := ParseCotahist(bytes.NewReader(body), dia)
	if err != nil {
		t.Fatal(err)
	}
	if got.Longos != 0 || len(got.Registros) != 2 {
		t.Fatalf("%+v", got)
	}
	por := map[string]Registro{}
	for _, reg := range got.Registros {
		por[reg.Ticker] = reg
	}
	petr := por["PETR4"]
	if petr.Classe != "acao" || petr.Cents != 3891 || petr.ISIN != "BRPETRACNPR6" || petr.NomRes != "PETROBRAS" {
		t.Fatalf("%+v", petr)
	}
	if FormatPreco(petr.Cents) != "38.91" {
		t.Fatal(FormatPreco(petr.Cents))
	}
	hglg := por["HGLG11"]
	if hglg.Classe != "fii" || hglg.Cents != 14100 || hglg.ISIN != "BRHGLGCTF004" || hglg.NomRes != "FII HGLG PAX" {
		t.Fatalf("%+v", hglg)
	}
	if FormatPreco(hglg.Cents) != "141.00" {
		t.Fatal(FormatPreco(hglg.Cents))
	}
}

func TestCotahistExcluiForaDoPadrao(t *testing.T) {
	dia := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	var buf bytes.Buffer
	buf.WriteString(registro("02", "IBOV11", "010", "IBO/", "0000001630000"))
	buf.WriteByte('\n')
	buf.WriteString(registro("14", "BOVA11", "010", "CI", "0000000001000"))
	buf.WriteByte('\n')
	buf.WriteString(registro("34", "AAPL34", "010", "DRN", "0000000002000"))
	buf.WriteByte('\n')
	buf.WriteString(registro("02", "PETR4", "020", "PN", "0000000003891"))
	buf.WriteByte('\n')
	buf.WriteString(registro("02", "ABCDEFG", "010", "ON", "0000000001000"))
	buf.WriteByte('\n')
	got, err := ParseCotahist(&buf, dia)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Registros) != 0 {
		t.Fatalf("entraram %+v", got.Registros)
	}
	if got.Longos != 1 {
		t.Fatalf("longos %d", got.Longos)
	}
}

func registro(bdi, ticker, tp, especi, preult string) string {
	b := bytes.Repeat([]byte(" "), 245)
	copy(b[0:], []byte("01"))
	copy(b[2:], []byte("20261216"))
	copy(b[10:], []byte(bdi))
	copy(b[12:], []byte(ticker))
	copy(b[24:], []byte(tp))
	copy(b[27:], []byte("NOME TESTE"))
	copy(b[39:], []byte(especi))
	copy(b[108:], []byte(preult))
	copy(b[230:], []byte("BRPETRACNPR6"))
	return string(b)
}
