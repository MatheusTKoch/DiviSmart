package db

import (
	"math/big"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestFormatNumericScale(t *testing.T) {
	cases := []struct {
		intDigits string
		exp       int32
		want      string
	}{
		{"1050", -2, "10.50"},
		{"1000", -2, "10.00"},
		{"5", -1, "0.5"},
		{"10", 0, "10"},
	}
	for _, tc := range cases {
		n := pgtype.Numeric{Int: bigInt(tc.intDigits), Exp: tc.exp, Valid: true}
		if got := FormatNumeric(n); got != tc.want {
			t.Errorf("FormatNumeric(%s e%d) = %s, want %s", tc.intDigits, tc.exp, got, tc.want)
		}
	}
}

func TestFormatTimestampUTC(t *testing.T) {
	ts := time.Date(2024, 6, 1, 15, 4, 5, 0, time.FixedZone("BRT", -3*3600))
	got := Normalize(pgtype.TimestamptzOID, ts)
	if got != "2024-06-01T18:04:05.000Z" {
		t.Fatalf("got %v", got)
	}
}

func bigInt(digits string) *big.Int {
	n := new(big.Int)
	n.SetString(digits, 10)
	return n
}
