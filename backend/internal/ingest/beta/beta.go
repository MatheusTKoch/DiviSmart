package beta

import (
	"math"
	"time"
)

func calcularRetornosDiarios(precos []float64) []float64 {
	if len(precos) < 2 {
		return []float64{}
	}
	out := make([]float64, 0, len(precos)-1)
	for i := 1; i < len(precos); i++ {
		out = append(out, (precos[i]-precos[i-1])/precos[i-1])
	}
	return out
}

func calcularBeta(acao, indice []float64) *float64 {
	n := len(acao)
	if len(indice) < n {
		n = len(indice)
	}
	if n < 2 {
		return nil
	}
	var mediaAcao, mediaIndice float64
	for i := 0; i < n; i++ {
		mediaAcao += acao[i]
		mediaIndice += indice[i]
	}
	mediaAcao /= float64(n)
	mediaIndice /= float64(n)
	var cov, variancia float64
	for i := 0; i < n; i++ {
		da := acao[i] - mediaAcao
		di := indice[i] - mediaIndice
		cov += da * di
		variancia += di * di
	}
	if variancia == 0 {
		return nil
	}
	beta := cov / variancia
	if math.IsNaN(beta) || math.IsInf(beta, 0) {
		return nil
	}
	return &beta
}

func betaArredondado(acao, indice []float64) *float64 {
	beta := calcularBeta(acao, indice)
	if beta == nil {
		return nil
	}
	v := math.Round(*beta*10000) / 10000
	return &v
}

// RetornosDiarios expõe a mesma série de retornos usada no cálculo local.
func RetornosDiarios(precos []float64) []float64 {
	return calcularRetornosDiarios(precos)
}

// Arredondado devolve o beta com quatro casas, ou nil.
func Arredondado(acao, indice []float64) *float64 {
	return betaArredondado(acao, indice)
}

// Barra é um fechamento diário.
type Barra struct {
	Data  string
	Close float64
}

func alinharPrecos(acao, indice []Barra) (precosAcao, precosIndice []float64) {
	idx := map[string]float64{}
	for _, item := range indice {
		if item.Close > 0 && !math.IsNaN(item.Close) {
			idx[item.Data] = item.Close
		}
	}
	var datas []string
	precos := map[string]float64{}
	for _, item := range acao {
		if item.Close > 0 && !math.IsNaN(item.Close) {
			if _, ok := idx[item.Data]; ok {
				datas = append(datas, item.Data)
				precos[item.Data] = item.Close
			}
		}
	}
	sortStrings(datas)
	for _, data := range datas {
		precosAcao = append(precosAcao, precos[data])
		precosIndice = append(precosIndice, idx[data])
	}
	return precosAcao, precosIndice
}

// Alinhar mantém só as datas presentes nas duas séries, em ordem.
func Alinhar(acao, indice []Barra) ([]float64, []float64) {
	return alinharPrecos(acao, indice)
}

func sortStrings(values []string) {
	for i := 1; i < len(values); i++ {
		j := i
		for j > 0 && values[j] < values[j-1] {
			values[j], values[j-1] = values[j-1], values[j]
			j--
		}
	}
}

func periodoBeta(agora time.Time, anos int) (inicio, fim string) {
	if anos <= 0 {
		anos = 1
	}
	inicioT := agora.AddDate(-anos, 0, 0)
	return inicioT.UTC().Format("2006-01-02"), agora.UTC().Format("2006-01-02")
}

// Periodo é a janela de um ano terminando em agora.
func Periodo(agora time.Time, anos int) (inicio, fim string) {
	return periodoBeta(agora, anos)
}
