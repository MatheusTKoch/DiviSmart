package tesouro

import "testing"

func TestSelecionarCSVMaisRecente(t *testing.T) {
	body := []byte(`{
		"result": {
			"metadata_modified": "2026-12-16T18:00:00.000000",
			"resources": [
				{"format": "JSON", "last_modified": "2026-12-16T18:00:00", "url": "https://exemplo/a.json"},
				{"format": "csv", "last_modified": "2026-12-15T00:00:00", "url": "https://exemplo/velho.csv"},
				{"format": "CSV", "last_modified": "2026-12-16T12:00:00", "url": "https://exemplo/novo.csv"}
			]
		}
	}`)
	got, err := SelecionarResource(body)
	if err != nil {
		t.Fatal(err)
	}
	if got.URL != "https://exemplo/novo.csv" || got.MetadataModified != "2026-12-16T18:00:00.000000" {
		t.Fatalf("%+v", got)
	}
}
