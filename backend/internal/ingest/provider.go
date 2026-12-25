package ingest

import (
	"context"
	"io"
	"time"

	"divismart/backend/internal/ingest/beta"
	"divismart/backend/internal/ingest/cvm"
	"divismart/backend/internal/ingest/news"
	"divismart/backend/internal/ingest/store"
	"divismart/backend/internal/ingest/tesouro"
	"divismart/backend/internal/ingest/yahoo"
)

// Store isola cada fonte na sua transação.
type Store interface {
	State(ctx context.Context, fonte string) (store.State, bool, error)
	ApplyPregao(ctx context.Context, in store.PregaoIn) error
	LimparMultiplos(ctx context.Context, data time.Time) error
	ApplyTesouro(ctx context.Context, dataBase time.Time, etag string, titulos []tesouro.Titulo) error
	ApplyInformes(ctx context.Context, etag string, informes []cvm.Informe) error
	RecalcularPVP(ctx context.Context) error
	EnsureFIIs(ctx context.Context, rows []store.FIIIn) error
	UpdateNomes(ctx context.Context, acoes, fiis map[string]string) error
	Precos(ctx context.Context, ticker string, inicio, fim time.Time) ([]beta.Barra, error)
	Indice(ctx context.Context, simbolo string, inicio, fim time.Time) ([]beta.Barra, error)
	AcoesBeta(ctx context.Context) ([]store.AcaoBeta, error)
	SetBeta(ctx context.Context, ticker string, valor float64) error
	UpsertIndice(ctx context.Context, simbolo string, barras []yahoo.Bar, somenteFaltantes bool) error
	UpsertCotacao(ctx context.Context, nome, valor string, quando time.Time) error
	ApplyNews(ctx context.Context, itens []news.Item) error
	UpsertFechamentos(ctx context.Context, rows []store.Fechamento) error
	EnsureCatalogo(ctx context.Context, acoes []store.AcaoIn, fiis []store.FIIIn) error
	SetState(ctx context.Context, fonte string, cursor *time.Time, etag string) error
	CatalogoAcoes(ctx context.Context) ([]store.CatalogoAtivo, error)
	CatalogoFIIs(ctx context.Context) ([]store.CatalogoAtivo, error)
	CatalogoTesouro(ctx context.Context) ([]store.CatalogoTesouro, error)
	UpsertDividendosAcoes(ctx context.Context, rows []store.DividendoIn) error
	UpsertDividendosFII(ctx context.Context, rows []store.DividendoIn) error
	UpsertDividendosTesouro(ctx context.Context, rows []store.DividendoIn) error
}

// PregaoSource entrega o CSV de negócios e o TXT do COTAHIST do dia.
type PregaoSource interface {
	Trade(ctx context.Context, dia time.Time) ([]byte, error)
	Cotahist(ctx context.Context, dia time.Time) ([]byte, error)
}

// InstrumentSource baixa o cadastro de um dia.
type InstrumentSource interface {
	Fetch(ctx context.Context, dia time.Time) ([]byte, error)
}

// TesouroSource devolve o CSV já escolhido e o metadata_modified.
type TesouroSource interface {
	Baixar(ctx context.Context) (csv []byte, etag string, err error)
}

// CVMSource baixa o ZIP mensal. 304 não reparsa.
type CVMSource interface {
	Zip(ctx context.Context, ano int) (body []byte, etag string, notModified bool, err error)
}

// YahooSource baixa um gráfico.
type YahooSource interface {
	Chart(ctx context.Context, symbol, rng string) ([]byte, error)
}

// NewsSource baixa um feed.
type NewsSource interface {
	Fetch(ctx context.Context, rawURL string) ([]byte, error)
}

// AnualSource abre o TXT do COTAHIST anual em stream.
type AnualSource interface {
	Abrir(ctx context.Context, ano int) (io.ReadCloser, error)
}

// Locker segura pg_try_advisory_lock na mesma conexão até o unlock.
type Locker interface {
	Lock(ctx context.Context) (unlock func(), acquired bool, err error)
}

// ProventoAcaoSource baixa o suplemento de uma companhia listada.
type ProventoAcaoSource interface {
	FetchCompany(ctx context.Context, issuingCompany string) ([]byte, error)
}

// ProventoFIISource baixa o suplemento de um FII.
type ProventoFIISource interface {
	FetchFund(ctx context.Context, identifierFund string) ([]byte, error)
}

// TesouroCupomSource baixa o CSV de cupons já escolhido no CKAN.
type TesouroCupomSource interface {
	Baixar(ctx context.Context) ([]byte, error)
}
