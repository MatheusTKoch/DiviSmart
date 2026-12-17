package money

import (
	"math/big"
	"strings"
)

// Parse lê um decimal com vírgula, ponto, ou os dois (ponto como milhar).
func Parse(s string) (*big.Rat, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, false
	}
	neg := false
	if strings.HasPrefix(s, "-") {
		neg = true
		s = strings.TrimSpace(strings.TrimPrefix(s, "-"))
	}
	if s == "" {
		return nil, false
	}
	if strings.Contains(s, ".") && strings.Contains(s, ",") {
		s = strings.ReplaceAll(s, ".", "")
		s = strings.ReplaceAll(s, ",", ".")
	} else if strings.Contains(s, ",") {
		s = strings.ReplaceAll(s, ",", ".")
	}
	r := new(big.Rat)
	if _, ok := r.SetString(s); !ok {
		return nil, false
	}
	if neg {
		r.Neg(r)
	}
	return r, true
}

// Round arredonda para `places` casas, meio para longe de zero.
func Round(r *big.Rat, places int) *big.Rat {
	if r == nil {
		return nil
	}
	if places < 0 {
		places = 0
	}
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(places)), nil)
	scaled := new(big.Rat).Mul(r, new(big.Rat).SetInt(scale))
	num := new(big.Int).Set(scaled.Num())
	den := new(big.Int).Set(scaled.Denom())
	quo, rem := new(big.Int).QuoRem(num, den, new(big.Int))
	twice := new(big.Int).Mul(new(big.Int).Abs(rem), big.NewInt(2))
	if twice.Cmp(den) >= 0 {
		if scaled.Sign() >= 0 {
			quo.Add(quo, big.NewInt(1))
		} else {
			quo.Sub(quo, big.NewInt(1))
		}
	}
	return new(big.Rat).SetFrac(quo, scale)
}

// Format imprime o racional já limitado a `places` casas.
// trim remove zeros à direita da parte decimal.
func Format(r *big.Rat, places int, trim bool) string {
	if r == nil {
		return ""
	}
	s := Round(r, places).FloatString(places)
	if trim && strings.Contains(s, ".") {
		s = strings.TrimRight(s, "0")
		s = strings.TrimRight(s, ".")
	}
	if s == "" || s == "-" || s == "-0" {
		return "0"
	}
	return s
}

// Quo divide e formata com casas fixas, sem cortar zeros.
func Quo(a, b *big.Rat, places int) (string, bool) {
	if a == nil || b == nil || b.Sign() == 0 {
		return "", false
	}
	return Format(new(big.Rat).Quo(a, b), places, false), true
}

// Cents converte um decimal para centavos, meio para longe de zero.
func Cents(s string) (int64, bool) {
	r, ok := Parse(s)
	if !ok {
		return 0, false
	}
	rounded := Round(r, 2)
	cents := new(big.Rat).Mul(rounded, big.NewRat(100, 1))
	if !cents.IsInt() {
		return 0, false
	}
	return cents.Num().Int64(), true
}

// FormatCents grava centavos como string decimal, sem float binário.
func FormatCents(cents int64) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	return sign + itoa(cents/100) + "." + pad2(cents%100)
}

func itoa(n int64) string {
	return big.NewInt(n).String()
}

func pad2(n int64) string {
	if n < 10 {
		return "0" + itoa(n)
	}
	return itoa(n)
}
