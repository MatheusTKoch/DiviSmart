package provento

import (
	"os"
	"testing"
	"time"
)

func TestParseRoundStatusUniquenessPETR(t *testing.T) {
	body, err := os.ReadFile("testdata/petr.json")
	if err != nil {
		t.Fatal(err)
	}
	brutos, err := ParseCompany(body)
	if err != nil {
		t.Fatal(err)
	}
	hoje := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	filtrados := FiltrarAcao(brutos, "PETR4", "BRPETRACNPR6", 2)
	if len(filtrados) != 4 {
		t.Fatalf("PETR4 filtrados %d", len(filtrados))
	}
	var linhas []Linha
	for _, row := range filtrados {
		linha, ok := Normalizar("PETR4", row, hoje)
		if !ok {
			t.Fatalf("normalizar %+v", row)
		}
		linhas = append(linhas, linha)
	}
	linhas = Dedup(linhas)
	if len(linhas) != 4 {
		t.Fatalf("unicidade %d", len(linhas))
	}
	var pago, previsto, jcp int
	for _, linha := range linhas {
		if linha.Valor != "1.21" && linha.Valor != "0.36" && linha.Valor != "0.23" && linha.Valor != "0.59" {
			t.Fatalf("valor %s", linha.Valor)
		}
		if linha.Status == StatusPago {
			pago++
		}
		if linha.Status == StatusPrevisto {
			previsto++
		}
		if linha.TipoProvento == "JCP" {
			jcp++
		}
		if linha.ISIN != "BRPETRACNPR6" {
			t.Fatalf("isin %s", linha.ISIN)
		}
	}
	if pago != 1 || previsto != 3 || jcp != 2 {
		t.Fatalf("pago=%d previsto=%d jcp=%d", pago, previsto, jcp)
	}
	if Status(time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC), hoje) != StatusPago {
		t.Fatal("pagamento no dia deve ser pago")
	}
	if TipoProvento("AMORTIZAÇÃO") != "Amortização" {
		t.Fatal(TipoProvento("AMORTIZAÇÃO"))
	}
	if TipoProvento("  BONIFICACAO ") != "BONIFICACAO" {
		t.Fatal(TipoProvento("  BONIFICACAO "))
	}
	if IssuingCompany("PETR4") != "PETR" || IdentifierFund("HGLG11") != "HGLG" || IdentifierFund("MXRF12") != "MXRF" {
		t.Fatal("raiz")
	}
	if brutos, err := ParseCompany(nil); err != nil || len(brutos) != 0 {
		t.Fatalf("company vazio %v %v", brutos, err)
	}
	if brutos, err := ParseFund([]byte("  ")); err != nil || len(brutos) != 0 {
		t.Fatalf("fund vazio %v %v", brutos, err)
	}
}

func TestFIIFiltroCTF(t *testing.T) {
	body, err := os.ReadFile("testdata/hglg.json")
	if err != nil {
		t.Fatal(err)
	}
	brutos, err := ParseFund(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(brutos) != 4 {
		t.Fatalf("brutos %d", len(brutos))
	}
	cotas := FiltrarCotas(brutos, "BRHGLGCTF004")
	if len(cotas) != 2 {
		t.Fatalf("cotas %d", len(cotas))
	}
	for _, row := range cotas {
		if !CotaISIN(row.ISIN) {
			t.Fatalf("recibo passou: %s", row.ISIN)
		}
	}
	hoje := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	linha, ok := Normalizar("HGLG11", cotas[1], hoje)
	if !ok || linha.Valor != "1.18" || linha.TipoProvento != "Rendimento" || linha.Status != StatusPago {
		t.Fatalf("%+v ok=%v", linha, ok)
	}
}

func TestValorRoundHalfAway(t *testing.T) {
	got, ok := ValorArredondado("1,215")
	if !ok || got != "1.22" {
		t.Fatalf("%q %v", got, ok)
	}
}

func TestCompanyURLBase64(t *testing.T) {
	got, err := CompanyURL("https://sistemaswebb3-listados.b3.com.br/listedCompaniesProxy/CompanyCall/GetListedSupplementCompany", "PETR")
	if err != nil {
		t.Fatal(err)
	}
	want := "https://sistemaswebb3-listados.b3.com.br/listedCompaniesProxy/CompanyCall/GetListedSupplementCompany/eyJpc3N1aW5nQ29tcGFueSI6IlBFVFIiLCJsYW5ndWFnZSI6InB0LWJyIn0="
	if got != want {
		t.Fatalf("%s", got)
	}
}
