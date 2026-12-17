package yahoo

import (
	"testing"
	"time"
)

func TestBarrasDe(t *testing.T) {
	const raw = `{"chart":{"result":[{"timestamp":[1717200000],"indicators":{"quote":[{"close":[10.5]}]}}]}}`
	_, bars, err := Parse([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	wantDate := time.Unix(1717200000, 0).UTC().Format("2006-01-02")
	if len(bars) != 1 || bars[0].Close != 10.5 || bars[0].Data != wantDate {
		t.Fatalf("%+v", bars)
	}
}

func TestURLEscapaSimbolo(t *testing.T) {
	got := URL("^BVSP", "5d")
	if got != "https://query1.finance.yahoo.com/v8/finance/chart/%5EBVSP?interval=1d&range=5d" {
		t.Fatal(got)
	}
}
