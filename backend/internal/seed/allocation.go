package seed

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

const CapitalDemo = 10_000

type Perfil struct {
	Chave   string
	Nome    string
	Tesouro float64
	Fii     float64
	Acoes   float64
	Limites struct {
		Tesouro int
		Fii     int
		Acoes   int
	}
}

type Acao struct {
	AcaoID        int
	Ticker        string
	DividendYield *float64
	Beta          *float64
	PrecoAtual    *float64
}

type Fii struct {
	FundoImobiliarioID int
	Ticker             string
	DividendYield      *float64
	PrecoAtual         *float64
}

type Tesouro struct {
	TesouroID          int
	Descricao          string
	InvestimentoMinimo *float64
	Vencimento         string
}

type Catalogo struct {
	Acoes    []Acao
	Fiis     []Fii
	Tesouros []Tesouro
}

type Posicao struct {
	ID             int
	Ticker         string
	Descricao      string
	ValorInvestido float64
	Quantidade     float64
}

type Valores struct {
	Tesouro float64
	Fii     float64
	Acoes   float64
}

type Carteira struct {
	Nome    string
	Chave   string
	Valores Valores
	Tesouro []Posicao
	Fii     []Posicao
	Acoes   []Posicao
}

var PerfisDemo = []Perfil{
	perfil("conservadora", "Carteira Conservadora", 70, 20, 10, 2, 2, 2),
	perfil("moderada", "Carteira Moderada", 40, 30, 30, 2, 3, 3),
	perfil("arrojada", "Carteira Arrojada", 10, 20, 70, 1, 2, 4),
}

var preferencia = map[string][]string{
	"conservadora": {"selic", "ipca", "prefixado", "outro"},
	"moderada":     {"ipca", "prefixado", "selic", "outro"},
	"arrojada":     {"prefixado", "ipca", "selic", "outro"},
}

var ptBR = collate.New(language.BrazilianPortuguese)

func perfil(chave, nome string, tesouro, fii, acoes float64, limT, limF, limA int) Perfil {
	p := Perfil{Chave: chave, Nome: nome, Tesouro: tesouro, Fii: fii, Acoes: acoes}
	p.Limites.Tesouro = limT
	p.Limites.Fii = limF
	p.Limites.Acoes = limA
	return p
}

func ClassificarTesouro(descricao string) string {
	texto := strings.ToLower(descricao)
	switch {
	case strings.Contains(texto, "selic"):
		return "selic"
	case strings.Contains(texto, "ipca"):
		return "ipca"
	case strings.Contains(texto, "prefix"):
		return "prefixado"
	default:
		return "outro"
	}
}

func CatalogoInsuficiente(c Catalogo) []string {
	var faltando []string
	if len(c.Acoes) == 0 {
		faltando = append(faltando, "ações")
	}
	if len(c.Fiis) == 0 {
		faltando = append(faltando, "FIIs")
	}
	if len(c.Tesouros) == 0 {
		faltando = append(faltando, "Tesouro Direto")
	}
	return faltando
}

func DividirValor(total float64, partes int) []float64 {
	if partes <= 0 {
		return nil
	}
	centavos := int(math.Round(total * 100))
	base := centavos / partes
	resto := centavos - base*partes
	out := make([]float64, partes)
	for i := range out {
		extra := 0
		if resto > 0 {
			extra = 1
			resto--
		}
		out[i] = float64(base+extra) / 100
	}
	return out
}

func ValoresPorClasse(capital float64, p Perfil) Valores {
	centavos := int(math.Round(capital * 100))
	partes := []int{
		int(math.Round(float64(centavos) * p.Tesouro / 100)),
		int(math.Round(float64(centavos) * p.Fii / 100)),
		int(math.Round(float64(centavos) * p.Acoes / 100)),
	}
	soma := partes[0] + partes[1] + partes[2]
	partes[2] += centavos - soma
	return Valores{
		Tesouro: float64(partes[0]) / 100,
		Fii:     float64(partes[1]) / 100,
		Acoes:   float64(partes[2]) / 100,
	}
}

func QuantidadePorPreco(valor float64, preco *float64, inteiro bool) float64 {
	if preco == nil || !finite(*preco) || *preco <= 0 {
		if inteiro {
			return 1
		}
		return 0.001
	}
	if inteiro {
		return math.Max(1, math.Round(valor / *preco))
	}
	q := math.Round((valor / *preco)*1000) / 1000
	return math.Max(0.001, q)
}

func QuantidadeTesouro(valor float64, minimo *float64) float64 {
	var preco *float64
	if minimo != nil && finite(*minimo) && *minimo > 0 {
		p := *minimo * 100
		preco = &p
	}
	return QuantidadePorPreco(valor, preco, false)
}

func EscolherTesouros(itens []Tesouro, chave string, limite int) []Tesouro {
	ordem := preferencia[chave]
	if ordem == nil {
		ordem = preferencia["moderada"]
	}
	longo := chave == "arrojada"
	out := append([]Tesouro(nil), itens...)
	sort.SliceStable(out, func(i, j int) bool {
		ia := indexOf(ordem, ClassificarTesouro(out[i].Descricao))
		ib := indexOf(ordem, ClassificarTesouro(out[j].Descricao))
		if ia != ib {
			return ia < ib
		}
		va := vencimentoMS(out[i].Vencimento)
		vb := vencimentoMS(out[j].Vencimento)
		if va != vb {
			if longo {
				return vb < va
			}
			return va < vb
		}
		return ptBR.CompareString(out[i].Descricao, out[j].Descricao) < 0
	})
	if len(out) > limite {
		out = out[:limite]
	}
	return out
}

func EscolherAcoes(itens []Acao, chave string, limite int) []Acao {
	if chave == "moderada" {
		return escolherDoMeio(itens, limite, func(a Acao) *float64 { return a.DividendYield }, func(a Acao) string { return a.Ticker })
	}
	out := append([]Acao(nil), itens...)
	sort.SliceStable(out, func(i, j int) bool {
		var cmp int
		if chave == "conservadora" {
			cmp = compararDesc(out[i].DividendYield, out[j].DividendYield)
			if cmp == 0 {
				cmp = compararAsc(out[i].Beta, out[j].Beta)
			}
		} else {
			cmp = compararDesc(out[i].Beta, out[j].Beta)
			if cmp == 0 {
				cmp = compararAsc(out[i].DividendYield, out[j].DividendYield)
			}
		}
		if cmp == 0 {
			cmp = strings.Compare(out[i].Ticker, out[j].Ticker)
		}
		return cmp < 0
	})
	if len(out) > limite {
		out = out[:limite]
	}
	return out
}

func EscolherFiis(itens []Fii, chave string, limite int) []Fii {
	if chave == "moderada" {
		return escolherDoMeioFii(itens, limite)
	}
	out := append([]Fii(nil), itens...)
	sort.SliceStable(out, func(i, j int) bool {
		var cmp int
		if chave == "conservadora" {
			cmp = compararDesc(out[i].DividendYield, out[j].DividendYield)
		} else {
			cmp = compararAsc(out[i].DividendYield, out[j].DividendYield)
		}
		if cmp == 0 {
			cmp = strings.Compare(out[i].Ticker, out[j].Ticker)
		}
		return cmp < 0
	})
	if len(out) > limite {
		out = out[:limite]
	}
	return out
}

func MontarCarteira(p Perfil, c Catalogo, capital float64) (Carteira, error) {
	if faltando := CatalogoInsuficiente(c); len(faltando) > 0 {
		return Carteira{}, fmt.Errorf("Catálogo incompleto para a demonstração: %s.", strings.Join(faltando, ", "))
	}
	if capital == 0 {
		capital = CapitalDemo
	}
	valores := ValoresPorClasse(capital, p)
	tesouros := EscolherTesouros(c.Tesouros, p.Chave, p.Limites.Tesouro)
	fiis := EscolherFiis(c.Fiis, p.Chave, p.Limites.Fii)
	acoes := EscolherAcoes(c.Acoes, p.Chave, p.Limites.Acoes)
	return Carteira{
		Nome:    p.Nome,
		Chave:   p.Chave,
		Valores: valores,
		Tesouro: atribuir(tesouros, valores.Tesouro, func(item Tesouro, valor float64) Posicao {
			return Posicao{
				ID:             item.TesouroID,
				Descricao:      item.Descricao,
				ValorInvestido: valor,
				Quantidade:     QuantidadeTesouro(valor, item.InvestimentoMinimo),
			}
		}),
		Fii: atribuir(fiis, valores.Fii, func(item Fii, valor float64) Posicao {
			return Posicao{
				ID:             item.FundoImobiliarioID,
				Ticker:         item.Ticker,
				ValorInvestido: valor,
				Quantidade:     QuantidadePorPreco(valor, item.PrecoAtual, true),
			}
		}),
		Acoes: atribuir(acoes, valores.Acoes, func(item Acao, valor float64) Posicao {
			return Posicao{
				ID:             item.AcaoID,
				Ticker:         item.Ticker,
				ValorInvestido: valor,
				Quantidade:     QuantidadePorPreco(valor, item.PrecoAtual, true),
			}
		}),
	}, nil
}

func atribuir[T any](itens []T, total float64, mapear func(T, float64) Posicao) []Posicao {
	valores := DividirValor(total, len(itens))
	out := make([]Posicao, len(itens))
	for i, item := range itens {
		out[i] = mapear(item, valores[i])
	}
	return out
}

func escolherDoMeio(itens []Acao, limite int, valor func(Acao) *float64, rotulo func(Acao) string) []Acao {
	ordenada := append([]Acao(nil), itens...)
	sort.SliceStable(ordenada, func(i, j int) bool {
		va, vb := valor(ordenada[i]), valor(ordenada[j])
		if va == nil && vb == nil {
			return strings.Compare(rotulo(ordenada[i]), rotulo(ordenada[j])) < 0
		}
		if va == nil {
			return false
		}
		if vb == nil {
			return true
		}
		if *va != *vb {
			return *va < *vb
		}
		return strings.Compare(rotulo(ordenada[i]), rotulo(ordenada[j])) < 0
	})
	if len(ordenada) <= limite {
		return ordenada
	}
	inicio := (len(ordenada) - limite) / 2
	return ordenada[inicio : inicio+limite]
}

func escolherDoMeioFii(itens []Fii, limite int) []Fii {
	ordenada := append([]Fii(nil), itens...)
	sort.SliceStable(ordenada, func(i, j int) bool {
		va, vb := ordenada[i].DividendYield, ordenada[j].DividendYield
		if va == nil && vb == nil {
			return strings.Compare(ordenada[i].Ticker, ordenada[j].Ticker) < 0
		}
		if va == nil {
			return false
		}
		if vb == nil {
			return true
		}
		if *va != *vb {
			return *va < *vb
		}
		return strings.Compare(ordenada[i].Ticker, ordenada[j].Ticker) < 0
	})
	if len(ordenada) <= limite {
		return ordenada
	}
	inicio := (len(ordenada) - limite) / 2
	return ordenada[inicio : inicio+limite]
}

func compararAsc(a, b *float64) int {
	if a == nil && b == nil {
		return 0
	}
	if a == nil {
		return 1
	}
	if b == nil {
		return -1
	}
	if *a < *b {
		return -1
	}
	if *a > *b {
		return 1
	}
	return 0
}

func compararDesc(a, b *float64) int {
	if a == nil && b == nil {
		return 0
	}
	if a == nil {
		return 1
	}
	if b == nil {
		return -1
	}
	if *b < *a {
		return -1
	}
	if *b > *a {
		return 1
	}
	return 0
}

func indexOf(list []string, v string) int {
	for i, item := range list {
		if item == v {
			return i
		}
	}
	return -1
}

func vencimentoMS(raw string) int64 {
	if raw == "" {
		return 0
	}
	if t, err := time.Parse("2006-01-02", raw); err == nil {
		return t.UTC().UnixMilli()
	}
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.UTC().UnixMilli()
	}
	return 0
}

func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func fptr(v float64) *float64 { return &v }
