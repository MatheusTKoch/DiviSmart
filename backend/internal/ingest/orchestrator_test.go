package ingest

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"divismart/backend/internal/ingest/beta"
	"divismart/backend/internal/ingest/cvm"
	"divismart/backend/internal/ingest/httpx"
	"divismart/backend/internal/ingest/news"
	"divismart/backend/internal/ingest/store"
	"divismart/backend/internal/ingest/tesouro"
	"divismart/backend/internal/ingest/yahoo"
)

func TestOrquestradorRecuaEMantemTesouroAusente(t *testing.T) {
	trade, cot := fixtures(t)
	pregao := &scriptPregao{trade: trade, cot: cot, bad: map[string]int{"2026-12-17": 400}}
	st := novoMem()
	st.titulos["Tesouro Prefixado 2027"] = memTitulo{Disponivel: true, Codigo: "ABC"}
	opt := opcoesBase(pregao, st)
	opt.Now = func() time.Time { return time.Date(2026, 12, 17, 15, 0, 0, 0, time.UTC) }
	if err := Execute(context.Background(), opt); err != nil {
		t.Fatal(err)
	}
	if len(pregao.calls) != 2 || !sameDay(pregao.calls[0], dia(2026, 12, 17)) || !sameDay(pregao.calls[1], dia(2026, 12, 16)) {
		t.Fatalf("chamadas %v", pregao.calls)
	}
	if len(st.pregoes) != 1 || !sameDay(st.pregoes[0], dia(2026, 12, 16)) {
		t.Fatalf("pregao aplicado %v", st.pregoes)
	}
	velho, ok := st.titulos["Tesouro Prefixado 2027"]
	if !ok || velho.Disponivel || velho.Codigo != "ABC" {
		t.Fatalf("titulo ausente %+v ok=%v", velho, ok)
	}
	if novo, ok := st.titulos["Tesouro Selic 2028"]; !ok || !novo.Disponivel {
		t.Fatalf("selic %+v", novo)
	}
}

func TestOrquestradorCursorNaoChamaProvedor(t *testing.T) {
	hoje := dia(2026, 12, 17)
	st := novoMem()
	st.state["b3_pregao"] = store.State{Cursor: &hoje}
	pregao := &scriptPregao{fail: true, t: t}
	opt := opcoesBase(pregao, st)
	opt.Now = func() time.Time { return time.Date(2026, 12, 17, 15, 0, 0, 0, time.UTC) }
	if err := Execute(context.Background(), opt); err != nil {
		t.Fatal(err)
	}
	if len(pregao.calls) != 0 || len(st.pregoes) != 0 {
		t.Fatalf("calls %v pregoes %v", pregao.calls, st.pregoes)
	}
}

func TestInstrumentosRecuaAlemDeDezDias(t *testing.T) {
	dir := t.TempDir()
	st := novoMem()
	src := &janelaInstrumentos{ok: dia(2026, 11, 12), body: []byte("TckrSymb;CrpnNm;ISIN\nPETR4;PETROBRAS;BRPETRACNPR6\n")}
	opt := Options{StateDir: dir, Store: st, Instruments: src}
	opt.instrumentos(context.Background(), dia(2026, 12, 23))
	if len(src.calls) <= 10 {
		t.Fatalf("janela curta demais: %d chamadas", len(src.calls))
	}
	got, err := os.ReadFile(filepath.Join(dir, "cache", "b3_instruments", "last.csv"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(got, []byte("PETR4")) {
		t.Fatalf("last.csv %q", got)
	}
	cur, ok := st.state["b3_instruments"]
	if !ok || cur.Cursor == nil || !sameDay(*cur.Cursor, dia(2026, 11, 12)) {
		t.Fatalf("state %+v ok=%v", cur, ok)
	}
}

func TestInstrumentosInvalidosPreservamLastCSV(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cache", "b3_instruments", "last.csv")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	original := []byte("TckrSymb;CrpnNm;ISIN\nPETR4;PETROBRAS;BRPETRACNPR6\n")
	if err := os.WriteFile(path, original, 0o644); err != nil {
		t.Fatal(err)
	}
	opt := Options{
		StateDir:    dir,
		Store:       novoMem(),
		Instruments: corpoInstrumentos{body: []byte("<html>erro</html>")},
	}
	opt.instrumentos(context.Background(), dia(2026, 12, 16))
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(original) {
		t.Fatalf("last.csv alterado: %q", got)
	}
}

func TestBetaErroNaoFalhaDaily(t *testing.T) {
	trade, cot := fixtures(t)
	st := novoMem()
	st.precosErr = errors.New("leitura de precos")
	opt := opcoesBase(&scriptPregao{trade: trade, cot: cot}, st)
	opt.Now = func() time.Time { return time.Date(2026, 12, 16, 15, 0, 0, 0, time.UTC) }
	if err := Execute(context.Background(), opt); err != nil {
		t.Fatal(err)
	}
}

func TestOrquestradorLimpaUmaVezEPreservaBetaCurto(t *testing.T) {
	trade, cot := fixtures(t)
	pregao := &scriptPregao{trade: trade, cot: cot}
	st := novoMem()
	pl, pvp, dy, betaV := 3.0, 2.0, 4.0, 1.25
	dyFii, pvpFii := 8.0, 0.9
	st.pl, st.pvp, st.dyAcao, st.beta = &pl, &pvp, &dy, &betaV
	st.dyFii, st.pvpFii = &dyFii, &pvpFii
	for i := 1; i <= 10; i++ {
		data := dia(2026, 12, i).Format("2006-01-02")
		st.precos = append(st.precos, beta.Barra{Data: data, Close: float64(10 + i)})
		st.indice = append(st.indice, beta.Barra{Data: data, Close: float64(100 + i)})
	}
	opt := opcoesBase(pregao, st)
	opt.Now = func() time.Time { return time.Date(2026, 12, 16, 15, 0, 0, 0, time.UTC) }
	if err := Execute(context.Background(), opt); err != nil {
		t.Fatal(err)
	}
	if st.limpezas != 1 || st.pl != nil || st.pvp != nil || st.dyAcao != nil || st.dyFii != nil {
		t.Fatalf("limpeza %+v", st)
	}
	if st.beta == nil || *st.beta != 1.25 || st.pvpFii == nil || *st.pvpFii != 0.9 || st.setBeta != 0 {
		t.Fatalf("beta %v pvpFii %v set %d", st.beta, st.pvpFii, st.setBeta)
	}
	nove := 9.0
	st.pl = &nove
	if err := Execute(context.Background(), opt); err != nil {
		t.Fatal(err)
	}
	if st.limpezas != 1 || st.pl == nil || *st.pl != 9 || st.beta == nil || *st.beta != 1.25 || st.setBeta != 0 {
		t.Fatalf("segunda limpezas=%d pl=%v beta=%v set=%d", st.limpezas, st.pl, st.beta, st.setBeta)
	}
}

func TestProventosFalhaNaoApagaDividendos(t *testing.T) {
	trade, cot := fixtures(t)
	st := novoMem()
	st.acoes = []store.CatalogoAtivo{{ID: 1, Ticker: "PETR4", ISIN: "BRPETRACNPR6"}}
	st.divAcoes = []store.DividendoIn{{AtivoID: 1, Valor: "1.21", TipoProvento: "Dividendo", Status: "pago"}}
	opt := opcoesBase(&scriptPregao{trade: trade, cot: cot}, st)
	opt.Now = func() time.Time { return time.Date(2026, 12, 16, 15, 0, 0, 0, time.UTC) }
	opt.ProventoAcao = erroProvento{}
	opt.ProventoFII = erroProvento{}
	opt.TesouroCupom = erroProvento{}
	if err := Execute(context.Background(), opt); err != nil {
		t.Fatal(err)
	}
	if len(st.divAcoes) != 1 || st.divAcoes[0].Valor != "1.21" {
		t.Fatalf("dividendos %+v", st.divAcoes)
	}
}

func TestProventosFIIIsinDivergenteNaoZeraCotas(t *testing.T) {
	trade, cot := fixtures(t)
	st := novoMem()
	st.fiis = []store.CatalogoAtivo{{ID: 7, Ticker: "HGLG11", ISIN: "BRHGLGCTF000"}}
	body, err := os.ReadFile("provento/testdata/hglg.json")
	if err != nil {
		t.Fatal(err)
	}
	opt := opcoesBase(&scriptPregao{trade: trade, cot: cot}, st)
	opt.Now = func() time.Time { return time.Date(2026, 12, 25, 15, 0, 0, 0, time.UTC) }
	opt.ProventoFII = corpoProvento{body: body}
	if err := Execute(context.Background(), opt); err != nil {
		t.Fatal(err)
	}
	if len(st.divFIIs) != 2 {
		t.Fatalf("dividendos fii %d", len(st.divFIIs))
	}
}

func TestProventosIngerePETRFiltrado(t *testing.T) {
	trade, cot := fixtures(t)
	st := novoMem()
	st.acoes = []store.CatalogoAtivo{
		{ID: 3, Ticker: "PETR3", ISIN: "BRPETRACNOR9"},
		{ID: 4, Ticker: "PETR4", ISIN: "BRPETRACNPR6"},
	}
	body, err := os.ReadFile("provento/testdata/petr.json")
	if err != nil {
		t.Fatal(err)
	}
	opt := opcoesBase(&scriptPregao{trade: trade, cot: cot}, st)
	opt.Now = func() time.Time { return time.Date(2026, 12, 25, 15, 0, 0, 0, time.UTC) }
	opt.ProventoAcao = corpoProvento{body: body}
	if err := Execute(context.Background(), opt); err != nil {
		t.Fatal(err)
	}
	var petr4 int
	for _, row := range st.divAcoes {
		if row.AtivoID == 4 {
			petr4++
		}
		if row.AtivoID == 3 && row.TipoProvento == "" {
			t.Fatal("tipo vazio")
		}
	}
	if petr4 != 4 {
		t.Fatalf("PETR4 %d total %d", petr4, len(st.divAcoes))
	}
}

func opcoesBase(pregao *scriptPregao, st *mem) Options {
	return Options{
		Mode:        "daily",
		Store:       st,
		Pregao:      pregao,
		Instruments: erroStatus{400},
		Tesouro:     fakeTesouro{csvTesouro},
		CVM:         erroStatus{404},
		Yahoo:       fakeYahoo{},
		News:        fakeNews{},
	}
}

func fixtures(t *testing.T) ([]byte, []byte) {
	t.Helper()
	trade, err := os.ReadFile("b3/testdata/trade_2026-12-16.csv")
	if err != nil {
		t.Fatal(err)
	}
	cot, err := os.ReadFile("b3/testdata/cotahist_petr4_hglg11.txt")
	if err != nil {
		t.Fatal(err)
	}
	return trade, cot
}

func dia(y, m, d int) time.Time {
	return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
}

const csvTesouro = "Tipo Titulo;Data Vencimento;Data Base;Taxa Compra Manha;Taxa Venda Manha;PU Compra Manha;PU Venda Manha;PU Base Manha\n" +
	"Tesouro Selic;01/03/2028;16/12/2026;0,04;0,01;100,00;99,00;100,00\n"

const chartMinimo = `{"chart":{"result":[{"meta":{"regularMarketPrice":10.5},"timestamp":[1717200000],"indicators":{"quote":[{"close":[10.5]}]}}]}}`

type scriptPregao struct {
	t     *testing.T
	fail  bool
	trade []byte
	cot   []byte
	bad   map[string]int
	calls []time.Time
}

func (p *scriptPregao) Trade(_ context.Context, dia time.Time) ([]byte, error) {
	if p.fail {
		p.t.Fatalf("trade chamado em %s", dia.Format("2006-01-02"))
	}
	p.calls = append(p.calls, dia)
	if code := p.bad[dia.Format("2006-01-02")]; code != 0 {
		return nil, &httpx.StatusError{Code: code, URL: "https://arquivos.b3.com.br/api/download/requestname"}
	}
	return p.trade, nil
}

func (p *scriptPregao) Cotahist(_ context.Context, dia time.Time) ([]byte, error) {
	if p.fail {
		p.t.Fatalf("cotahist chamado em %s", dia.Format("2006-01-02"))
	}
	if code := p.bad[dia.Format("2006-01-02")]; code != 0 {
		return nil, &httpx.StatusError{Code: code}
	}
	return p.cot, nil
}

type corpoInstrumentos struct{ body []byte }

func (c corpoInstrumentos) Fetch(context.Context, time.Time) ([]byte, error) {
	return c.body, nil
}

type janelaInstrumentos struct {
	ok    time.Time
	body  []byte
	calls []time.Time
}

func (j *janelaInstrumentos) Fetch(_ context.Context, day time.Time) ([]byte, error) {
	j.calls = append(j.calls, day)
	if sameDay(day, j.ok) {
		return j.body, nil
	}
	return nil, &httpx.StatusError{Code: 400}
}

type erroStatus struct{ code int }

func (e erroStatus) Fetch(context.Context, time.Time) ([]byte, error) {
	return nil, &httpx.StatusError{Code: e.code}
}

func (e erroStatus) Zip(context.Context, int) ([]byte, string, bool, error) {
	return nil, "", false, &httpx.StatusError{Code: e.code}
}

type fakeTesouro struct{ body string }

func (f fakeTesouro) Baixar(context.Context) ([]byte, string, error) {
	return []byte(f.body), "etag", nil
}

type fakeYahoo struct{}

func (fakeYahoo) Chart(context.Context, string, string) ([]byte, error) {
	return []byte(chartMinimo), nil
}

type fakeNews struct{}

func (fakeNews) Fetch(context.Context, string) ([]byte, error) {
	return nil, errors.New("feed indisponivel")
}

type memTitulo struct {
	Disponivel bool
	Codigo     string
}

type mem struct {
	state      map[string]store.State
	pregoes    []time.Time
	limpezas   int
	pl         *float64
	pvp        *float64
	dyAcao     *float64
	beta       *float64
	dyFii      *float64
	pvpFii     *float64
	titulos    map[string]memTitulo
	setBeta    int
	precos     []beta.Barra
	precosErr  error
	indice     []beta.Barra
	acoes      []store.CatalogoAtivo
	fiis       []store.CatalogoAtivo
	tesouroCat []store.CatalogoTesouro
	divAcoes   []store.DividendoIn
	divFIIs    []store.DividendoIn
	divTesouro []store.DividendoIn
}

func novoMem() *mem {
	return &mem{state: map[string]store.State{}, titulos: map[string]memTitulo{}}
}

func (m *mem) State(_ context.Context, fonte string) (store.State, bool, error) {
	st, ok := m.state[fonte]
	return st, ok, nil
}

func (m *mem) ApplyPregao(_ context.Context, in store.PregaoIn) error {
	m.pregoes = append(m.pregoes, in.Data)
	m.state["b3_pregao"] = store.State{Cursor: &in.Data}
	return nil
}

func (m *mem) LimparMultiplos(_ context.Context, data time.Time) error {
	m.limpezas++
	m.pl, m.pvp, m.dyAcao = nil, nil, nil
	m.dyFii = nil
	m.state["multiplos_limpos"] = store.State{Cursor: &data}
	return nil
}

func (m *mem) ApplyTesouro(_ context.Context, data time.Time, etag string, titulos []tesouro.Titulo) error {
	for nome, row := range m.titulos {
		row.Disponivel = false
		m.titulos[nome] = row
	}
	for _, titulo := range titulos {
		prev := m.titulos[titulo.Descricao]
		prev.Disponivel = true
		m.titulos[titulo.Descricao] = prev
	}
	m.state["tesouro"] = store.State{Cursor: &data, ETag: etag}
	return nil
}

func (m *mem) ApplyInformes(context.Context, string, []cvm.Informe) error { return nil }
func (m *mem) RecalcularPVP(context.Context) error                        { return nil }
func (m *mem) EnsureFIIs(context.Context, []store.FIIIn) error            { return nil }
func (m *mem) UpdateNomes(context.Context, map[string]string, map[string]string) error {
	return nil
}
func (m *mem) Precos(context.Context, string, time.Time, time.Time) ([]beta.Barra, error) {
	if m.precosErr != nil {
		return nil, m.precosErr
	}
	return m.precos, nil
}
func (m *mem) Indice(context.Context, string, time.Time, time.Time) ([]beta.Barra, error) {
	return m.indice, nil
}
func (m *mem) AcoesBeta(context.Context) ([]store.AcaoBeta, error) {
	return []store.AcaoBeta{{Ticker: "PETR4", Beta: m.beta}}, nil
}
func (m *mem) SetBeta(context.Context, string, float64) error {
	m.setBeta++
	return nil
}
func (m *mem) UpsertIndice(context.Context, string, []yahoo.Bar, bool) error { return nil }
func (m *mem) UpsertCotacao(context.Context, string, string, time.Time) error {
	return nil
}
func (m *mem) ApplyNews(context.Context, []news.Item) error                { return nil }
func (m *mem) UpsertFechamentos(context.Context, []store.Fechamento) error { return nil }
func (m *mem) EnsureCatalogo(context.Context, []store.AcaoIn, []store.FIIIn) error {
	return nil
}

type erroProvento struct{}

func (erroProvento) FetchCompany(context.Context, string) ([]byte, error) {
	return nil, errors.New("b3 indisponivel")
}
func (erroProvento) FetchFund(context.Context, string) ([]byte, error) {
	return nil, errors.New("b3 indisponivel")
}
func (erroProvento) Baixar(context.Context) ([]byte, error) {
	return nil, errors.New("cupom indisponivel")
}

type corpoProvento struct{ body []byte }

func (c corpoProvento) FetchCompany(context.Context, string) ([]byte, error) {
	return c.body, nil
}

func (c corpoProvento) FetchFund(context.Context, string) ([]byte, error) {
	return c.body, nil
}

func (m *mem) SetState(_ context.Context, fonte string, cursor *time.Time, etag string) error {
	m.state[fonte] = store.State{Cursor: cursor, ETag: etag}
	return nil
}
func (m *mem) CatalogoAcoes(context.Context) ([]store.CatalogoAtivo, error) {
	return m.acoes, nil
}
func (m *mem) CatalogoFIIs(context.Context) ([]store.CatalogoAtivo, error) {
	return m.fiis, nil
}
func (m *mem) CatalogoTesouro(context.Context) ([]store.CatalogoTesouro, error) {
	return m.tesouroCat, nil
}
func (m *mem) UpsertDividendosAcoes(_ context.Context, rows []store.DividendoIn) error {
	m.divAcoes = append(m.divAcoes, rows...)
	return nil
}
func (m *mem) UpsertDividendosFII(_ context.Context, rows []store.DividendoIn) error {
	m.divFIIs = append(m.divFIIs, rows...)
	return nil
}
func (m *mem) UpsertDividendosTesouro(_ context.Context, rows []store.DividendoIn) error {
	m.divTesouro = append(m.divTesouro, rows...)
	return nil
}
