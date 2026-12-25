package b3

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestParseInstrumentosLatin1(t *testing.T) {
	raw := []byte("Status do Arquivo: Final\nTckrSymb;CrpnNm;ISIN\nHGLG11;FUNDO IMOBILI")
	raw = append(raw, 0xC1) // Á em Latin-1
	raw = append(raw, []byte("RIO;BRHGLGCTF004\n")...)
	if utf8.Valid(raw) {
		t.Fatal("fixture deveria estar em Latin-1")
	}
	items, err := ParseInstrumentos(strings.NewReader(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Ticker != "HGLG11" || items[0].CrpnNm != "FUNDO IMOBILIÁRIO" {
		t.Fatalf("%+v", items)
	}
	if !utf8.ValidString(items[0].CrpnNm) {
		t.Fatal("nome ainda nao e UTF-8")
	}
}
