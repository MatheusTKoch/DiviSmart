package ingest

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
	_ "time/tzdata"

	"divismart/backend/internal/config"
	"divismart/backend/internal/db"
	"divismart/backend/internal/ingest/b3"
	"divismart/backend/internal/ingest/beta"
	"divismart/backend/internal/ingest/cvm"
	"divismart/backend/internal/ingest/httpx"
	"divismart/backend/internal/ingest/news"
	"divismart/backend/internal/ingest/provento"
	"divismart/backend/internal/ingest/store"
	"divismart/backend/internal/ingest/tesouro"
	"divismart/backend/internal/ingest/yahoo"
	"github.com/jackc/pgx/v5/pgxpool"
)

const advisoryLock = int64(87421031)

// A B3 passou a responder 400 no CSV InstrumentsConsolidated depois de 2026-11-12.
// A janela precisa alcançar o último arquivo ainda publicado.
const instrumentosJanela = 90

// Options liga o orquestrador aos provedores. Testes trocam os provedores.
type Options struct {
	Mode            string
	Now             func() time.Time
	StateDir        string
	BackfillTimeout time.Duration
	Store           Store
	Locker          Locker
	Pregao          PregaoSource
	Instruments     InstrumentSource
	Tesouro         TesouroSource
	CVM             CVMSource
	Yahoo           YahooSource
	News            NewsSource
	Anual           AnualSource
	ProventoAcao    ProventoAcaoSource
	ProventoFII     ProventoFIISource
	TesouroCupom    TesouroCupomSource
}

// Run abre o banco, segura o advisory lock e executa daily ou backfill.
func Run(ctx context.Context, cfg config.Config, mode string) error {
	pool, err := db.Open(ctx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()
	client := httpx.New(cfg)
	st := store.New(pool)
	dir := cfg.StateDir
	if dir == "" {
		dir = "."
	}
	opt := Options{
		Mode:            mode,
		StateDir:        dir,
		BackfillTimeout: cfg.IngestBackfillTimeout,
		Store:           st,
		Locker:          pgLocker{pool: pool},
		Pregao:          realPregao{HTTP: client, Arquivos: cfg.B3ArquivosBase, CotahistBase: cfg.B3CotahistBase},
		Instruments:     realInstruments{HTTP: client, Base: cfg.B3ArquivosBase},
		Tesouro:         realTesouro{HTTP: client, URL: cfg.TesouroCKANURL, Dir: dir, Store: st},
		CVM:             realCVM{HTTP: client, Base: cfg.CVMFIIMensalURL},
		Yahoo:           realYahoo{HTTP: client},
		News:            realNews{HTTP: client},
		Anual:           realAnual{HTTP: client, Base: cfg.B3CotahistBase, Timeout: cfg.IngestBackfillTimeout},
		ProventoAcao:    realProventoAcao{HTTP: client, Base: cfg.B3ListedCompanyURL},
		ProventoFII:     realProventoFII{HTTP: client, Base: cfg.B3ListedFundsURL},
		TesouroCupom:    realTesouroCupom{HTTP: client, URL: cfg.TesouroCupomCKANURL},
	}
	return Execute(ctx, opt)
}

// Execute roda o modo com os provedores recebidos.
func Execute(ctx context.Context, opt Options) error {
	if opt.Locker != nil {
		unlock, ok, err := opt.Locker.Lock(ctx)
		if err != nil {
			return err
		}
		if !ok {
			log.Println("ingestão já em andamento")
			return nil
		}
		defer unlock()
	}
	if normalize(opt.Mode) == "backfill" {
		return opt.backfill(ctx)
	}
	return opt.daily(ctx)
}

func normalize(mode string) string {
	if strings.EqualFold(strings.TrimSpace(mode), "backfill") {
		return "backfill"
	}
	return "daily"
}

func (o Options) hoje() time.Time {
	now := time.Now()
	if o.Now != nil {
		now = o.Now()
	}
	t := now.In(saoPaulo())
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func saoPaulo() *time.Location {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		return time.FixedZone("America/Sao_Paulo", -3*3600)
	}
	return loc
}

func (o Options) daily(ctx context.Context) error {
	var fatal error
	day, ok, err := o.pregao(ctx)
	if err != nil {
		fatal = err
		log.Printf("fonte=b3_pregao status=erro %v", err)
	} else if ok {
		if err := o.limpar(ctx, day); err != nil {
			fatal = err
		}
		o.instrumentos(ctx, day)
	}
	if err := o.tesouro(ctx); err != nil {
		log.Printf("fonte=tesouro status=erro %v", err)
		if fatal == nil {
			fatal = err
		}
	}
	o.cvm(ctx)
	fim := day
	if fim.IsZero() {
		if st, tem, err := o.Store.State(ctx, "b3_pregao"); err == nil && tem && st.Cursor != nil {
			fim = *st.Cursor
		}
	}
	if !fim.IsZero() {
		if err := o.beta(ctx, fim); err != nil {
			log.Printf("fonte=beta status=erro %v", err)
		}
	}
	o.yahooDaily(ctx)
	o.rss(ctx)
	o.proventosAcoes(ctx)
	o.proventosFIIs(ctx)
	o.proventosTesouro(ctx)
	return fatal
}

func (o Options) pregao(ctx context.Context) (time.Time, bool, error) {
	if o.Pregao == nil {
		return time.Time{}, false, fmt.Errorf("pregao ausente")
	}
	hoje := o.hoje()
	st, tem, err := o.Store.State(ctx, "b3_pregao")
	if err != nil {
		return time.Time{}, false, err
	}
	crpn := o.crpnCache()
	for i := 0; i < 10; i++ {
		day := hoje.AddDate(0, 0, -i)
		if tem && st.Cursor != nil && sameDay(*st.Cursor, day) {
			return day, true, nil
		}
		tradeBody, err := o.Pregao.Trade(ctx, day)
		if recuar(err) {
			continue
		}
		if err != nil {
			return time.Time{}, false, err
		}
		trades, err := b3.ParseTrade(tradeBody, day)
		if errors.Is(err, b3.ErrNaoFinal) {
			continue
		}
		if err != nil {
			return time.Time{}, false, err
		}
		cotBody, err := o.Pregao.Cotahist(ctx, day)
		if recuar(err) {
			continue
		}
		if err != nil {
			return time.Time{}, false, err
		}
		cot, err := b3.ParseCotahist(bytes.NewReader(cotBody), day)
		if err != nil {
			return time.Time{}, false, err
		}
		if cot.Longos > 0 {
			log.Printf("cotahist tickers longos ignorados: %d", cot.Longos)
		}
		if err := o.Store.ApplyPregao(ctx, montarPregao(day, trades, cot, crpn)); err != nil {
			return time.Time{}, false, err
		}
		return day, true, nil
	}
	return time.Time{}, false, fmt.Errorf("pregao indisponivel")
}

func montarPregao(day time.Time, trades map[string]b3.Negocio, cot b3.Resultado, crpn map[string]string) store.PregaoIn {
	in := store.PregaoIn{Data: day}
	for _, reg := range cot.Registros {
		lastOK := false
		var last int64
		isin := reg.ISIN
		if n, ok := trades[reg.Ticker]; ok {
			lastOK = true
			last = n.Cents
			if isin == "" {
				isin = n.ISIN
			}
		}
		cents, tem, diverge := b3.Preco(lastOK, last, reg.TemPreco, reg.Cents)
		if diverge {
			log.Printf("preco divergente ticker=%s last=%s cotahist=%s; usando last", reg.Ticker, b3.FormatPreco(last), b3.FormatPreco(reg.Cents))
		}
		preco := ""
		if tem {
			preco = b3.FormatPreco(cents)
		}
		nomeLongo := ""
		if crpn != nil {
			nomeLongo = crpn[reg.Ticker]
		}
		switch reg.Classe {
		case "acao":
			in.Acoes = append(in.Acoes, store.AcaoIn{
				Ticker: reg.Ticker, Nomres: reg.NomRes, Crpn: nomeLongo, ISIN: isin, Preco: preco, Data: day,
			})
			if tem {
				in.Fechamentos = append(in.Fechamentos, store.Fechamento{Ticker: reg.Ticker, Data: day, Preco: preco})
			}
		case "fii":
			in.FIIs = append(in.FIIs, store.FIIIn{
				Ticker: reg.Ticker, Nomres: reg.NomRes, ISIN: isin, Preco: preco, Data: day,
			})
		}
	}
	return in
}

func (o Options) limpar(ctx context.Context, day time.Time) error {
	_, tem, err := o.Store.State(ctx, "multiplos_limpos")
	if err != nil {
		return err
	}
	if tem {
		return nil
	}
	return o.Store.LimparMultiplos(ctx, day)
}

func (o Options) instrumentos(ctx context.Context, start time.Time) {
	if o.Instruments == nil || start.IsZero() {
		return
	}
	var ultimo error
	recuos := 0
	for i := 0; i < instrumentosJanela; i++ {
		day := start.AddDate(0, 0, -i)
		body, err := o.Instruments.Fetch(ctx, day)
		if recuar(err) {
			recuos++
			ultimo = err
			continue
		}
		if err != nil {
			log.Printf("fonte=b3_instruments status=erro %v", err)
			return
		}
		items, err := b3.ParseInstrumentos(bytes.NewReader(body))
		if err != nil {
			log.Printf("fonte=b3_instruments status=erro %v", err)
			return
		}
		o.saveLast(body)
		nomes := b3.Nomes(items)
		if err := o.Store.UpdateNomes(ctx, nomes, nomes); err != nil {
			log.Printf("fonte=b3_instruments status=erro %v", err)
			return
		}
		if err := o.Store.SetState(ctx, "b3_instruments", &day, ""); err != nil {
			log.Printf("fonte=b3_instruments status=erro %v", err)
		}
		log.Printf("fonte=b3_instruments status=ok data=%s instrumentos=%d recuos=%d", day.Format("2006-01-02"), len(items), recuos)
		return
	}
	if ultimo != nil {
		log.Printf("fonte=b3_instruments status=erro janela esgotada dias=%d recuos=%d ultimo=%v", instrumentosJanela, recuos, ultimo)
		return
	}
	log.Printf("fonte=b3_instruments status=erro janela esgotada dias=%d", instrumentosJanela)
}

func (o Options) tesouro(ctx context.Context) error {
	if o.Tesouro == nil {
		return fmt.Errorf("tesouro ausente")
	}
	body, etag, err := o.Tesouro.Baixar(ctx)
	if err != nil {
		return err
	}
	linhas, err := tesouro.ParseCSV(bytes.NewReader(body))
	if err != nil {
		return err
	}
	lote, err := tesouro.Preparar(linhas)
	if err != nil {
		var dup *tesouro.ErroDuplicado
		if errors.As(err, &dup) {
			log.Printf("tesouro nome duplicado: %s", dup.Nome)
		}
		return err
	}
	return o.Store.ApplyTesouro(ctx, lote.DataBase, etag, lote.Titulos)
}

func (o Options) cvm(ctx context.Context) {
	if o.CVM == nil {
		return
	}
	ano := o.hoje().Year()
	var (
		body  []byte
		etag  string
		nm    bool
		err   error
		usado int
	)
	for _, y := range []int{ano, ano - 1} {
		body, etag, nm, err = o.CVM.Zip(ctx, y)
		if err == nil {
			usado = y
			break
		}
		if recuar(err) {
			continue
		}
		log.Printf("fonte=cvm_fii status=erro %v", err)
		o.recalcular(ctx)
		return
	}
	if err != nil {
		log.Printf("fonte=cvm_fii status=erro %v", err)
		o.recalcular(ctx)
		return
	}
	if nm {
		o.recalcular(ctx)
		return
	}
	geral, comp, err := cvm.CSVsDoZip(body, usado)
	if err != nil {
		log.Printf("fonte=cvm_fii status=erro %v", err)
		o.recalcular(ctx)
		return
	}
	infs, err := cvm.Parse(geral, comp)
	if err != nil {
		log.Printf("fonte=cvm_fii status=erro %v", err)
		o.recalcular(ctx)
		return
	}
	if err := o.Store.ApplyInformes(ctx, etag, infs); err != nil {
		log.Printf("fonte=cvm_fii status=erro %v", err)
	}
	o.ensureFIIInforme(ctx, infs)
	o.recalcular(ctx)
}

func (o Options) recalcular(ctx context.Context) {
	if err := o.Store.RecalcularPVP(ctx); err != nil {
		log.Printf("fonte=cvm_fii status=erro %v", err)
	}
}

func (o Options) ensureFIIInforme(ctx context.Context, infs []cvm.Informe) {
	items := o.instrumentosCache()
	if len(items) == 0 {
		return
	}
	mapa := b3.MapaISIN(items)
	var rows []store.FIIIn
	vistos := map[string]struct{}{}
	for _, inf := range infs {
		ticker, ok := mapa[inf.ISIN]
		if !ok {
			continue
		}
		if _, done := vistos[ticker]; done {
			continue
		}
		vistos[ticker] = struct{}{}
		rows = append(rows, store.FIIIn{
			Ticker: ticker, Nomres: inf.Nome, NomeInforme: inf.Nome, ISIN: inf.ISIN,
		})
	}
	if len(rows) == 0 {
		return
	}
	if err := o.Store.EnsureFIIs(ctx, rows); err != nil {
		log.Printf("fonte=cvm_fii status=erro %v", err)
	}
}

func (o Options) beta(ctx context.Context, fim time.Time) error {
	inicioS, fimS := beta.Periodo(fim, 1)
	inicio, err := time.Parse("2006-01-02", inicioS)
	if err != nil {
		return err
	}
	ate, err := time.Parse("2006-01-02", fimS)
	if err != nil {
		return err
	}
	indice, err := o.Store.Indice(ctx, "^BVSP", inicio, ate)
	if err != nil {
		return err
	}
	acoes, err := o.Store.AcoesBeta(ctx)
	if err != nil {
		return err
	}
	for _, acao := range acoes {
		precos, err := o.Store.Precos(ctx, acao.Ticker, inicio, ate)
		if err != nil {
			return err
		}
		pa, pi := beta.Alinhar(precos, indice)
		if len(pa) < 60 {
			continue
		}
		valor := beta.Arredondado(beta.RetornosDiarios(pa), beta.RetornosDiarios(pi))
		if valor == nil {
			continue
		}
		if err := o.Store.SetBeta(ctx, acao.Ticker, *valor); err != nil {
			return err
		}
	}
	return nil
}

func (o Options) yahooDaily(ctx context.Context) {
	if o.Yahoo == nil {
		return
	}
	chamadas := []struct {
		sym    string
		rng    string
		indice bool
	}{
		{"^BVSP", "5d", true},
		{"GC=F", "1d", false},
		{"^GSPC", "1d", false},
		{"^DJI", "1d", false},
	}
	for _, c := range chamadas {
		if err := o.yahooUm(ctx, c.sym, c.rng, c.indice); err != nil {
			log.Printf("fonte=yahoo status=erro %s %v", c.sym, err)
		}
	}
}

func (o Options) yahooUm(ctx context.Context, symbol, rng string, indice bool) error {
	body, err := o.Yahoo.Chart(ctx, symbol, rng)
	if err != nil {
		return err
	}
	price, bars, err := yahoo.Parse(body)
	if err != nil {
		return err
	}
	if indice {
		if err := o.Store.UpsertIndice(ctx, symbol, bars, rng != "2y"); err != nil {
			return err
		}
		max := ""
		for _, bar := range bars {
			if bar.Data > max {
				max = bar.Data
			}
		}
		if max != "" {
			t, err := time.Parse("2006-01-02", max)
			if err == nil {
				_ = o.Store.SetState(ctx, "bvsp", &t, "")
			}
		}
		return nil
	}
	nome := map[string]string{"GC=F": "Ouro/USD", "^GSPC": "S&P 500", "^DJI": "DowJones"}[symbol]
	if nome == "" || price == nil {
		return fmt.Errorf("sem cotacao %s", symbol)
	}
	return o.Store.UpsertCotacao(ctx, nome, fmt.Sprintf("%.2f", *price), time.Now())
}

func (o Options) rss(ctx context.Context) {
	if o.News == nil {
		return
	}
	var itens []news.Item
	algum := false
	for _, feed := range news.Feeds() {
		body, err := o.News.Fetch(ctx, feed.URL)
		if err != nil {
			log.Printf("fonte=rss status=erro %s %v", feed.Fonte, err)
			continue
		}
		parsed, err := news.Parse(body, feed.Fonte)
		if err != nil {
			log.Printf("fonte=rss status=erro %s %v", feed.Fonte, err)
			continue
		}
		algum = true
		itens = append(itens, parsed...)
	}
	if !algum {
		return
	}
	if err := o.Store.ApplyNews(ctx, itens); err != nil {
		log.Printf("fonte=rss status=erro %v", err)
	}
}

func (o Options) backfill(ctx context.Context) error {
	if o.Anual == nil {
		return fmt.Errorf("cotahist anual ausente")
	}
	hoje := o.hoje()
	crpn := o.crpnCache()
	acoes := map[string]b3.Registro{}
	fiis := map[string]b3.Registro{}
	var max time.Time
	algum := false
	var batch []store.Fechamento
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		err := o.Store.UpsertFechamentos(ctx, batch)
		batch = nil
		return err
	}
	for _, ano := range []int{hoje.Year() - 1, hoje.Year()} {
		rc, err := o.Anual.Abrir(ctx, ano)
		if recuar(err) {
			log.Printf("fonte=b3_pregao status=erro cotahist anual %d ausente", ano)
			continue
		}
		if err != nil {
			return err
		}
		longos, err := b3.ParseStream(rc, nil, func(reg b3.Registro) error {
			if reg.Data.After(max) {
				max = reg.Data
			}
			switch reg.Classe {
			case "acao":
				if prev, ok := acoes[reg.Ticker]; !ok || !reg.Data.Before(prev.Data) {
					acoes[reg.Ticker] = reg
				}
				if reg.TemPreco {
					batch = append(batch, store.Fechamento{
						Ticker: reg.Ticker, Data: reg.Data, Preco: b3.FormatPreco(reg.Cents),
					})
					if len(batch) >= 1000 {
						return flush()
					}
				}
			case "fii":
				if prev, ok := fiis[reg.Ticker]; !ok || !reg.Data.Before(prev.Data) {
					fiis[reg.Ticker] = reg
				}
			}
			return nil
		})
		rc.Close()
		if err != nil {
			return err
		}
		if err := flush(); err != nil {
			return err
		}
		if longos > 0 {
			log.Printf("cotahist tickers longos ignorados: %d", longos)
		}
		algum = true
	}
	if !algum {
		return fmt.Errorf("backfill sem cotahist")
	}
	var acaoIn []store.AcaoIn
	for _, reg := range acoes {
		item := store.AcaoIn{
			Ticker: reg.Ticker, Nomres: reg.NomRes, ISIN: reg.ISIN, Data: reg.Data,
		}
		if crpn != nil {
			item.Crpn = crpn[reg.Ticker]
		}
		if reg.TemPreco {
			item.Preco = b3.FormatPreco(reg.Cents)
		}
		acaoIn = append(acaoIn, item)
	}
	var fiiIn []store.FIIIn
	for _, reg := range fiis {
		item := store.FIIIn{
			Ticker: reg.Ticker, Nomres: reg.NomRes, ISIN: reg.ISIN, Data: reg.Data,
		}
		if reg.TemPreco {
			item.Preco = b3.FormatPreco(reg.Cents)
		}
		fiiIn = append(fiiIn, item)
	}
	if err := o.Store.EnsureCatalogo(ctx, acaoIn, fiiIn); err != nil {
		return err
	}
	if !max.IsZero() {
		if err := o.Store.SetState(ctx, "backfill_cotahist", &max, ""); err != nil {
			return err
		}
	}
	if o.Yahoo != nil {
		if err := o.yahooUm(ctx, "^BVSP", "2y", true); err != nil {
			log.Printf("fonte=yahoo status=erro %v", err)
		}
	}
	if !max.IsZero() {
		if err := o.beta(ctx, max); err != nil {
			return err
		}
	}
	return nil
}

func (o Options) crpnCache() map[string]string {
	nomes := b3.Nomes(o.instrumentosCache())
	if len(nomes) == 0 {
		return nil
	}
	return nomes
}

func (o Options) instrumentosCache() []b3.Instrumento {
	if o.StateDir == "" {
		return nil
	}
	f, err := os.Open(filepath.Join(o.StateDir, "cache", "b3_instruments", "last.csv"))
	if err != nil {
		return nil
	}
	defer f.Close()
	items, err := b3.ParseInstrumentos(f)
	if err != nil {
		return nil
	}
	return items
}

func (o Options) saveLast(body []byte) {
	if o.StateDir == "" || len(body) == 0 {
		return
	}
	dir := filepath.Join(o.StateDir, "cache", "b3_instruments")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	_ = os.WriteFile(filepath.Join(dir, "last.csv"), body, 0o644)
}

func (o Options) proventosAcoes(ctx context.Context) {
	if o.ProventoAcao == nil || o.Store == nil {
		log.Printf("fonte=b3_proventos_acoes status=erro provedor ausente")
		return
	}
	catalogo, err := o.Store.CatalogoAcoes(ctx)
	if err != nil {
		log.Printf("fonte=b3_proventos_acoes status=erro %v", err)
		return
	}
	if len(catalogo) == 0 {
		log.Printf("fonte=b3_proventos_acoes status=vazio motivo=catalogo vazio ativos=0 gravados=0")
		return
	}
	hoje := o.hoje()
	byTicker := map[string]store.CatalogoAtivo{}
	var tickers []string
	for _, item := range catalogo {
		item.ISIN = strings.ToUpper(strings.TrimSpace(item.ISIN))
		byTicker[item.Ticker] = item
		tickers = append(tickers, item.Ticker)
	}
	raizes := provento.RootTickers(tickers)
	var gravar []store.DividendoIn
	var consultas, erros, brutosN, filtradosN, normalizadosN, fallbacks int
	for raiz, grupo := range raizes {
		consultas++
		body, err := o.ProventoAcao.FetchCompany(ctx, raiz)
		if err != nil {
			erros++
			log.Printf("fonte=b3_proventos_acoes status=erro %s %v", raiz, err)
			continue
		}
		brutos, err := provento.ParseCompany(body)
		if err != nil {
			erros++
			log.Printf("fonte=b3_proventos_acoes status=erro %s %v", raiz, err)
			continue
		}
		brutosN += len(brutos)
		for _, ticker := range grupo {
			item := byTicker[ticker]
			filtrados := provento.FiltrarAcao(brutos, ticker, item.ISIN, len(grupo))
			if len(filtrados) == 0 && item.ISIN != "" {
				if alt := provento.FiltrarAcao(brutos, ticker, "", len(grupo)); len(alt) > 0 {
					fallbacks++
					filtrados = alt
				}
			}
			filtradosN += len(filtrados)
			var linhas []provento.Linha
			for _, bruto := range filtrados {
				linha, ok := provento.Normalizar(ticker, bruto, hoje)
				if !ok {
					continue
				}
				normalizadosN++
				linhas = append(linhas, linha)
			}
			for _, linha := range provento.Dedup(linhas) {
				gravar = append(gravar, store.DividendoIn{
					AtivoID: item.ID, DataPagamento: linha.DataPagamento, Valor: linha.Valor,
					DataCom: linha.DataCom, TipoProvento: linha.TipoProvento, Status: linha.Status,
				})
			}
		}
	}
	if err := o.Store.UpsertDividendosAcoes(ctx, gravar); err != nil {
		log.Printf("fonte=b3_proventos_acoes status=erro %v", err)
		return
	}
	if len(gravar) == 0 {
		log.Printf("fonte=b3_proventos_acoes status=vazio motivo=%s ativos=%d consultas=%d erros=%d brutos=%d filtrados=%d normalizados=%d fallback_isin=%d gravados=0",
			motivoProventoVazio(erros, consultas, brutosN, filtradosN, normalizadosN),
			len(catalogo), consultas, erros, brutosN, filtradosN, normalizadosN, fallbacks)
		return
	}
	log.Printf("fonte=b3_proventos_acoes status=ok ativos=%d consultas=%d erros=%d brutos=%d filtrados=%d normalizados=%d fallback_isin=%d gravados=%d",
		len(catalogo), consultas, erros, brutosN, filtradosN, normalizadosN, fallbacks, len(gravar))
}

func (o Options) proventosFIIs(ctx context.Context) {
	if o.ProventoFII == nil || o.Store == nil {
		log.Printf("fonte=b3_proventos_fii status=erro provedor ausente")
		return
	}
	catalogo, err := o.Store.CatalogoFIIs(ctx)
	if err != nil {
		log.Printf("fonte=b3_proventos_fii status=erro %v", err)
		return
	}
	if len(catalogo) == 0 {
		log.Printf("fonte=b3_proventos_fii status=vazio motivo=catalogo vazio ativos=0 gravados=0")
		return
	}
	hoje := o.hoje()
	byTicker := map[string]store.CatalogoAtivo{}
	var tickers []string
	for _, item := range catalogo {
		item.ISIN = strings.ToUpper(strings.TrimSpace(item.ISIN))
		byTicker[item.Ticker] = item
		tickers = append(tickers, item.Ticker)
	}
	fundos := provento.FundTickers(tickers)
	var gravar []store.DividendoIn
	var consultas, erros, brutosN, filtradosN, normalizadosN, fallbacks int
	for ident, grupo := range fundos {
		consultas++
		body, err := o.ProventoFII.FetchFund(ctx, ident)
		if err != nil {
			erros++
			log.Printf("fonte=b3_proventos_fii status=erro %s %v", ident, err)
			continue
		}
		brutos, err := provento.ParseFund(body)
		if err != nil {
			erros++
			log.Printf("fonte=b3_proventos_fii status=erro %s %v", ident, err)
			continue
		}
		brutosN += len(brutos)
		for _, ticker := range grupo {
			item := byTicker[ticker]
			filtrados := provento.FiltrarCotas(brutos, item.ISIN)
			if len(filtrados) == 0 && item.ISIN != "" && strings.HasSuffix(ticker, "11") {
				if alt := provento.FiltrarCotas(brutos, ""); len(alt) > 0 {
					fallbacks++
					filtrados = alt
				}
			}
			filtradosN += len(filtrados)
			var linhas []provento.Linha
			for _, bruto := range filtrados {
				linha, ok := provento.Normalizar(ticker, bruto, hoje)
				if !ok {
					continue
				}
				normalizadosN++
				linhas = append(linhas, linha)
			}
			for _, linha := range provento.Dedup(linhas) {
				gravar = append(gravar, store.DividendoIn{
					AtivoID: item.ID, DataPagamento: linha.DataPagamento, Valor: linha.Valor,
					DataCom: linha.DataCom, TipoProvento: linha.TipoProvento, Status: linha.Status,
				})
			}
		}
	}
	if err := o.Store.UpsertDividendosFII(ctx, gravar); err != nil {
		log.Printf("fonte=b3_proventos_fii status=erro %v", err)
		return
	}
	if len(gravar) == 0 {
		log.Printf("fonte=b3_proventos_fii status=vazio motivo=%s ativos=%d consultas=%d erros=%d brutos=%d filtrados=%d normalizados=%d fallback_isin=%d gravados=0",
			motivoProventoVazio(erros, consultas, brutosN, filtradosN, normalizadosN),
			len(catalogo), consultas, erros, brutosN, filtradosN, normalizadosN, fallbacks)
		return
	}
	log.Printf("fonte=b3_proventos_fii status=ok ativos=%d consultas=%d erros=%d brutos=%d filtrados=%d normalizados=%d fallback_isin=%d gravados=%d",
		len(catalogo), consultas, erros, brutosN, filtradosN, normalizadosN, fallbacks, len(gravar))
}

func (o Options) proventosTesouro(ctx context.Context) {
	if o.TesouroCupom == nil || o.Store == nil {
		log.Printf("fonte=tesouro_cupom status=erro provedor ausente")
		return
	}
	body, err := o.TesouroCupom.Baixar(ctx)
	if err != nil {
		log.Printf("fonte=tesouro_cupom status=erro %v", err)
		return
	}
	cupons, err := tesouro.ParseCupons(bytes.NewReader(body))
	if err != nil {
		log.Printf("fonte=tesouro_cupom status=erro %v", err)
		return
	}
	catalogo, err := o.Store.CatalogoTesouro(ctx)
	if err != nil {
		log.Printf("fonte=tesouro_cupom status=erro %v", err)
		return
	}
	if len(catalogo) == 0 {
		log.Printf("fonte=tesouro_cupom status=vazio motivo=catalogo vazio cupons=%d catalogo=0 gravados=0", len(cupons))
		return
	}
	ids := map[string]int{}
	for _, item := range catalogo {
		ids[strings.TrimSpace(item.Descricao)] = item.ID
	}
	hoje := o.hoje()
	var gravar []store.DividendoIn
	vistos := map[string]struct{}{}
	casados := 0
	for _, cupom := range cupons {
		id, ok := tesouro.CasarCatalogo(cupom, ids)
		if !ok {
			continue
		}
		casados++
		chave := provento.ChaveUnica(id, cupom.DataResgate, "Cupom")
		if _, dup := vistos[chave]; dup {
			continue
		}
		vistos[chave] = struct{}{}
		gravar = append(gravar, store.DividendoIn{
			AtivoID:       id,
			DataPagamento: cupom.DataResgate,
			Valor:         cupom.ValorPagamento,
			TipoProvento:  "Cupom",
			Status:        provento.Status(cupom.DataResgate, hoje),
		})
	}
	if err := o.Store.UpsertDividendosTesouro(ctx, gravar); err != nil {
		log.Printf("fonte=tesouro_cupom status=erro %v", err)
		return
	}
	if len(gravar) == 0 {
		motivo := "nenhum cupom casou com o catalogo"
		if len(cupons) == 0 {
			motivo = "csv sem cupons validos"
		}
		log.Printf("fonte=tesouro_cupom status=vazio motivo=%s cupons=%d catalogo=%d casados=%d gravados=0",
			motivo, len(cupons), len(catalogo), casados)
		return
	}
	log.Printf("fonte=tesouro_cupom status=ok cupons=%d catalogo=%d casados=%d gravados=%d",
		len(cupons), len(catalogo), casados, len(gravar))
}

func motivoProventoVazio(erros, consultas, brutos, filtrados, normalizados int) string {
	switch {
	case consultas == 0:
		return "nenhuma consulta montada a partir do catalogo"
	case erros == consultas:
		return "todas as consultas falharam"
	case brutos == 0:
		return "respostas sem cashDividends"
	case filtrados == 0:
		return "isin ou classe descartou todos os registros"
	case normalizados == 0:
		return "datas ou valores invalidos"
	default:
		return "nada restou apos deduplicar"
	}
}

func recuar(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, b3.ErrNaoFinal) {
		return true
	}
	var st *httpx.StatusError
	if errors.As(err, &st) && (st.Code == 400 || st.Code == 404) {
		return true
	}
	return false
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.UTC().Date()
	by, bm, bd := b.UTC().Date()
	return ay == by && am == bm && ad == bd
}

type pgLocker struct{ pool *pgxpool.Pool }

func (p pgLocker) Lock(ctx context.Context) (func(), bool, error) {
	conn, err := p.pool.Acquire(ctx)
	if err != nil {
		return nil, false, err
	}
	var ok bool
	if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock($1)`, advisoryLock).Scan(&ok); err != nil {
		conn.Release()
		return nil, false, err
	}
	if !ok {
		conn.Release()
		return nil, false, nil
	}
	unlock := func() {
		_, _ = conn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, advisoryLock)
		conn.Release()
	}
	return unlock, true, nil
}

type realPregao struct {
	HTTP         *httpx.Client
	Arquivos     string
	CotahistBase string
}

func (p realPregao) Trade(ctx context.Context, dia time.Time) ([]byte, error) {
	return b3.BaixarArquivo(ctx, p.HTTP, p.Arquivos, "TradeInformationConsolidated", dia, 20<<20)
}

func (p realPregao) Cotahist(ctx context.Context, dia time.Time) ([]byte, error) {
	res, err := p.HTTP.Get(ctx, httpx.Request{
		URL:      b3.CotahistDailyURL(p.CotahistBase, dia),
		Fonte:    "b3_cotahist",
		Chave:    "D" + dia.Format("20060102"),
		MaxBytes: 5 << 20,
		Cache:    true,
	})
	if err != nil {
		return nil, err
	}
	return b3.TXTDoZip(res.Body)
}

type realInstruments struct {
	HTTP *httpx.Client
	Base string
}

func (p realInstruments) Fetch(ctx context.Context, dia time.Time) ([]byte, error) {
	return b3.BaixarArquivo(ctx, p.HTTP, p.Base, "InstrumentsConsolidated", dia, 40<<20)
}

type realTesouro struct {
	HTTP  *httpx.Client
	URL   string
	Dir   string
	Store Store
}

func (t realTesouro) Baixar(ctx context.Context) ([]byte, string, error) {
	meta, err := t.HTTP.Get(ctx, httpx.Request{URL: t.URL, MaxBytes: 2 << 20, Cache: false})
	if err != nil {
		return nil, "", err
	}
	res, err := tesouro.SelecionarResource(meta.Body)
	if err != nil {
		return nil, "", err
	}
	path := filepath.Join(t.Dir, "cache", "tesouro", "precos.csv")
	if t.Store != nil {
		st, ok, err := t.Store.State(ctx, "tesouro")
		if err != nil {
			return nil, "", err
		}
		if ok && st.ETag == res.MetadataModified && res.MetadataModified != "" {
			if body, err := os.ReadFile(path); err == nil && len(body) > 0 {
				return body, res.MetadataModified, nil
			}
		}
	}
	arq, err := t.HTTP.Get(ctx, httpx.Request{
		URL:      res.URL,
		Fonte:    "tesouro",
		Chave:    "precos.csv",
		MaxBytes: 40 << 20,
		Cache:    true,
	})
	if err != nil {
		return nil, "", err
	}
	if len(arq.Body) > 0 {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, "", err
		}
		if err := os.WriteFile(path, arq.Body, 0o644); err != nil {
			return nil, "", err
		}
	}
	return arq.Body, res.MetadataModified, nil
}

type realCVM struct {
	HTTP *httpx.Client
	Base string
}

func (c realCVM) Zip(ctx context.Context, ano int) ([]byte, string, bool, error) {
	raw := strings.TrimRight(c.Base, "/") + fmt.Sprintf("/inf_mensal_fii_%d.zip", ano)
	res, err := c.HTTP.Get(ctx, httpx.Request{
		URL:      raw,
		Fonte:    "cvm_fii",
		Chave:    fmt.Sprintf("inf-%d", ano),
		MaxBytes: 20 << 20,
		Cache:    true,
	})
	if err != nil {
		return nil, "", false, err
	}
	return res.Body, res.ETag, res.NotModified, nil
}

type realYahoo struct{ HTTP *httpx.Client }

func (y realYahoo) Chart(ctx context.Context, symbol, rng string) ([]byte, error) {
	res, err := y.HTTP.Get(ctx, httpx.Request{
		URL:       yahoo.URL(symbol, rng),
		Fonte:     "yahoo",
		Chave:     symbol + "-" + rng,
		MaxBytes:  8 << 20,
		UserAgent: yahoo.ChromeUA,
		Cache:     true,
	})
	if err != nil {
		return nil, err
	}
	return res.Body, nil
}

type realNews struct{ HTTP *httpx.Client }

func (n realNews) Fetch(ctx context.Context, rawURL string) ([]byte, error) {
	res, err := n.HTTP.Get(ctx, httpx.Request{
		URL:      rawURL,
		Fonte:    "rss",
		Chave:    strings.TrimPrefix(rawURL, "https://"),
		MaxBytes: 5 << 20,
		Cache:    true,
	})
	if err != nil {
		return nil, err
	}
	return res.Body, nil
}

type realAnual struct {
	HTTP    *httpx.Client
	Base    string
	Timeout time.Duration
}

type realProventoAcao struct {
	HTTP *httpx.Client
	Base string
}

func (p realProventoAcao) FetchCompany(ctx context.Context, issuingCompany string) ([]byte, error) {
	rawURL, err := provento.CompanyURL(p.Base, issuingCompany)
	if err != nil {
		return nil, err
	}
	res, err := p.HTTP.Get(ctx, httpx.Request{
		URL:      rawURL,
		Fonte:    "b3_proventos_acoes",
		Chave:    issuingCompany,
		MaxBytes: 4 << 20,
		Cache:    true,
	})
	if err != nil {
		return nil, err
	}
	return res.Body, nil
}

type realProventoFII struct {
	HTTP *httpx.Client
	Base string
}

func (p realProventoFII) FetchFund(ctx context.Context, identifierFund string) ([]byte, error) {
	rawURL, err := provento.FundURL(p.Base, identifierFund)
	if err != nil {
		return nil, err
	}
	res, err := p.HTTP.Get(ctx, httpx.Request{
		URL:      rawURL,
		Fonte:    "b3_proventos_fii",
		Chave:    identifierFund,
		MaxBytes: 4 << 20,
		Cache:    true,
	})
	if err != nil {
		return nil, err
	}
	return res.Body, nil
}

type realTesouroCupom struct {
	HTTP *httpx.Client
	URL  string
}

func (t realTesouroCupom) Baixar(ctx context.Context) ([]byte, error) {
	meta, err := t.HTTP.Get(ctx, httpx.Request{URL: t.URL, MaxBytes: 2 << 20, Cache: false})
	if err != nil {
		return nil, err
	}
	res, err := tesouro.SelecionarCupom(meta.Body)
	if err != nil {
		return nil, err
	}
	arq, err := t.HTTP.Get(ctx, httpx.Request{
		URL:      res.URL,
		Fonte:    "tesouro_cupom",
		Chave:    "cupom.csv",
		MaxBytes: 20 << 20,
		Cache:    true,
	})
	if err != nil {
		return nil, err
	}
	return arq.Body, nil
}

func (a realAnual) Abrir(ctx context.Context, ano int) (io.ReadCloser, error) {
	res, err := a.HTTP.Get(ctx, httpx.Request{
		URL:      b3.CotahistAnualURL(a.Base, ano),
		Fonte:    "b3_cotahist",
		Chave:    fmt.Sprintf("A%d", ano),
		MaxBytes: 200 << 20,
		Timeout:  a.Timeout,
		Cache:    true,
		Stream:   true,
	})
	if err != nil {
		return nil, err
	}
	if res.Path == "" {
		return nil, fmt.Errorf("cotahist anual %d sem arquivo", ano)
	}
	return b3.AbrirTXTAnual(res.Path)
}
