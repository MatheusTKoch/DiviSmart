package scrape

import (
	"encoding/json"
	"testing"
	"time"
)

func TestBarrasDe(t *testing.T) {
	const raw = `{"chart":{"result":[{"timestamp":[1717200000],"indicators":{"quote":[{"close":[10.5]}]}}]}}`
	var payload chartPayload
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		t.Fatal(err)
	}
	got := barrasDe(payload)
	wantDate := time.Unix(1717200000, 0).UTC().Format("2006-01-02")
	if len(got) != 1 || got[0].Close != 10.5 || got[0].Data != wantDate {
		t.Fatalf("%+v", got)
	}
}
