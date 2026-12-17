package tesouro

import (
	"fmt"
	"math/big"
	"strings"
	"time"

	"divismart/backend/internal/money"
)

// Titulo is defined in ckan.go. Nome e Indexador ficam aqui.

// Nome aplica o ano do vencimento. Educa+ e Renda+ têm fórmula própria.
func Nome(tipo string, vencimento time.Time) string {
	ano := vencimento.Year()
	low := strings.ToLower(tipo)
	switch {
	case strings.Contains(low, "educa+"):
		return fmt.Sprintf("Tesouro Educa+ %d", ano-4)
	case strings.Contains(low, "renda+"):
		return fmt.Sprintf("Tesouro Renda+ Aposentadoria Extra %d", ano-19)
	default:
		return strings.TrimSpace(tipo) + " " + fmt.Sprintf("%d", ano)
	}
}

// Indexador segue a ordem selic, igpm, ipca, educa, renda, prefix.
func Indexador(tipo string) *string {
	low := strings.ToLower(tipo)
	switch {
	case strings.Contains(low, "selic"):
		return ptr("selic")
	case strings.Contains(low, "igpm"):
		return ptr("igpm")
	case strings.Contains(low, "ipca"):
		return ptr("ipca")
	case strings.Contains(low, "educa"):
		return ptr("ipca")
	case strings.Contains(low, "renda"):
		return ptr("ipca")
	case strings.Contains(low, "prefix"):
		return ptr("prefixado")
	default:
		return nil
	}
}

func ptr(s string) *string { return &s }

// MinimoPU é o PU de compra dividido por 100, duas casas, meio para longe de zero.
func MinimoPU(pu string) (string, bool) {
	r, ok := money.Parse(pu)
	if !ok || r.Sign() <= 0 {
		return "", false
	}
	div := new(big.Rat).Quo(r, big.NewRat(100, 1))
	return money.Format(div, 2, false), true
}

// Taxa guarda o número publicado com no máximo quatro casas.
func Taxa(s string) (string, bool) {
	r, ok := money.Parse(s)
	if !ok {
		return "", false
	}
	return money.Format(r, 4, true), true
}
