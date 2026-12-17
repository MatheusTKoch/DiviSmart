package store

import "time"

// State é uma linha de ingest_state.
type State struct {
	Cursor *time.Time
	ETag   string
}

// AcaoIn é uma ação classificada.
type AcaoIn struct {
	Ticker string
	Nomres string
	Crpn   string
	ISIN   string
	Preco  string
	Data   time.Time
}

// FIIIn é um fundo classificado.
type FIIIn struct {
	Ticker      string
	Nomres      string
	NomeInforme string
	ISIN        string
	Preco       string
	Data        time.Time
}

// Fechamento é um preço de ação na série local.
type Fechamento struct {
	Ticker string
	Data   time.Time
	Preco  string
}

// PregaoIn é o resultado dos dois arquivos do mesmo pregão.
type PregaoIn struct {
	Data        time.Time
	Acoes       []AcaoIn
	FIIs        []FIIIn
	Fechamentos []Fechamento
}

// AcaoBeta é o beta já gravado.
type AcaoBeta struct {
	Ticker string
	Beta   *float64
}
