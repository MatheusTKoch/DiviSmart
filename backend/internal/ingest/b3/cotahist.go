package b3

import (
	"archive/zip"
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

// Registro é uma linha TIPREG 01 já classificada.
type Registro struct {
	Data     time.Time
	Ticker   string
	CodBDI   string
	TpMerc   string
	NomRes   string
	Especi   string
	ISIN     string
	Cents    int64
	TemPreco bool
	Classe   string
}

// Resultado agrega a fita e a contagem de tickers longos.
type Resultado struct {
	Registros []Registro
	Longos    int
}

// ParseCotahist lê o TXT Latin-1. Linha curta é ignorada; linha longa usa os primeiros 245.
func ParseCotahist(r io.Reader, dia time.Time) (Resultado, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	var out Resultado
	for sc.Scan() {
		raw := bytes.TrimRight(sc.Bytes(), "\r")
		if len(raw) < 245 {
			continue
		}
		raw = raw[:245]
		reg, longo, ok := parseRegistro(raw, dia)
		if longo {
			out.Longos++
		}
		if ok {
			out.Registros = append(out.Registros, reg)
		}
	}
	if err := sc.Err(); err != nil {
		return Resultado{}, err
	}
	return out, nil
}

func parseRegistro(raw []byte, dia time.Time) (Registro, bool, bool) {
	tip := latin1(raw[0:2])
	data := latin1(raw[2:10])
	codbdi := latin1(raw[10:12])
	codneg := latin1(raw[12:24])
	tpmerc := latin1(raw[24:27])
	nomres := strings.TrimSpace(latin1(raw[27:39]))
	especi := latin1(raw[39:49])
	preult := latin1(raw[108:121])
	isin := strings.TrimSpace(latin1(raw[230:242]))

	ticker := strings.TrimSpace(codneg)
	if len(ticker) > 6 {
		return Registro{}, true, false
	}
	if tip != "01" || tpmerc != "010" {
		return Registro{}, false, false
	}
	if !tickerValido(ticker) {
		return Registro{}, false, false
	}
	quando, ok := parseDataB3(data)
	if !ok || !mesmoDia(quando, dia) {
		return Registro{}, false, false
	}
	classe := Classe(codbdi, ticker, especi)
	if classe == "" {
		return Registro{}, false, false
	}
	reg := Registro{
		Data:   quando,
		Ticker: ticker,
		CodBDI: codbdi,
		TpMerc: tpmerc,
		NomRes: nomres,
		Especi: strings.TrimSpace(especi),
		ISIN:   strings.ToUpper(isin),
		Classe: classe,
	}
	if n, err := strconv.ParseInt(strings.TrimSpace(preult), 10, 64); err == nil && n > 0 {
		reg.Cents = n
		reg.TemPreco = true
	}
	return reg, false, true
}

// Classe devolve "acao", "fii" ou vazio. IBOV11 e espécie IBO ficam de fora.
func Classe(codbdi, ticker, especi string) string {
	switch codbdi {
	case "02":
		if ticker == "IBOV11" || strings.HasPrefix(strings.TrimSpace(especi), "IBO") {
			return ""
		}
		return "acao"
	case "12":
		return "fii"
	default:
		return ""
	}
}

func tickerValido(t string) bool {
	if t == "" || len(t) > 6 {
		return false
	}
	for _, r := range t {
		if (r < 'A' || r > 'Z') && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}

func parseDataB3(s string) (time.Time, bool) {
	if len(s) != 8 {
		return time.Time{}, false
	}
	t, err := time.Parse("20060102", s)
	if err != nil {
		return time.Time{}, false
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), true
}

func mesmoDia(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

func latin1(b []byte) string {
	if utf8.Valid(b) && !temAlto(b) {
		return string(b)
	}
	s, err := charmap.ISO8859_1.NewDecoder().String(string(b))
	if err != nil {
		return string(b)
	}
	return s
}

func temAlto(b []byte) bool {
	for _, c := range b {
		if c >= 0x80 {
			return true
		}
	}
	return false
}

// EscolherNome aplica CrpnNm ou o nome do informe quando existem.
// NOMRES não substitui uma descrição com mais de 12 caracteres.
func EscolherNome(atual, nomeLongo, nomres, ticker string) string {
	nomeLongo = strings.TrimSpace(nomeLongo)
	nomres = strings.TrimSpace(nomres)
	atual = strings.TrimSpace(atual)
	if nomeLongo != "" {
		return nomeLongo
	}
	if len([]rune(atual)) > 12 {
		return atual
	}
	if nomres != "" {
		return nomres
	}
	if atual != "" {
		return atual
	}
	if ticker != "" {
		return ticker
	}
	return " "
}

// ParseStream percorre o TXT sem acumular a fita inteira.
func ParseStream(r io.Reader, dia *time.Time, fn func(Registro) error) (longos int, err error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		raw := bytes.TrimRight(sc.Bytes(), "\r")
		if len(raw) < 245 {
			continue
		}
		raw = raw[:245]
		quando, ok := parseDataB3(latin1(raw[2:10]))
		if !ok {
			continue
		}
		reg, longo, keep := parseRegistro(raw, quando)
		if longo {
			longos++
		}
		if !keep {
			continue
		}
		if dia != nil && !mesmoDia(reg.Data, *dia) {
			continue
		}
		if err := fn(reg); err != nil {
			return longos, err
		}
	}
	return longos, sc.Err()
}

func FormatPreco(cents int64) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	return fmt.Sprintf("%s%d.%02d", sign, cents/100, cents%100)
}

// TXTDoZip lê o .TXT de um ZIP diário já em memória.
func TXTDoZip(body []byte) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return nil, err
	}
	for _, f := range zr.File {
		if !strings.EqualFold(filepathExt(f.Name), ".txt") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		return io.ReadAll(rc)
	}
	return nil, errors.New("zip sem txt")
}

// AbrirTXTAnual abre o .TXT do ZIP anual em disco, sem carregar o arquivo inteiro.
func AbrirTXTAnual(path string) (io.ReadCloser, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	for _, f := range zr.File {
		if !strings.EqualFold(filepathExt(f.Name), ".txt") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			zr.Close()
			return nil, err
		}
		return &zipTXT{rc: rc, zr: zr}, nil
	}
	zr.Close()
	return nil, errors.New("zip sem txt")
}

type zipTXT struct {
	rc io.ReadCloser
	zr *zip.ReadCloser
}

func (z *zipTXT) Read(p []byte) (int, error) { return z.rc.Read(p) }

func (z *zipTXT) Close() error {
	err1 := z.rc.Close()
	err2 := z.zr.Close()
	if err1 != nil {
		return err1
	}
	return err2
}

func filepathExt(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	if i := strings.LastIndex(name, "/"); i >= 0 {
		name = name[i+1:]
	}
	if i := strings.LastIndex(name, "."); i >= 0 {
		return strings.ToLower(name[i:])
	}
	return ""
}
