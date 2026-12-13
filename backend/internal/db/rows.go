package db

import (
	"context"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// QueryMaps returns rows in the shape node-pg JSON used:
// int2/int4 as numbers, int8 as strings, numeric as the Postgres text,
// timestamps as UTC ISO-8601 with milliseconds, null as null.
func QueryMaps(ctx context.Context, pool *pgxpool.Pool, sql string, args ...any) ([]map[string]any, error) {
	rows, err := pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	descs := rows.FieldDescriptions()
	out := make([]map[string]any, 0)
	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			return nil, err
		}
		row := make(map[string]any, len(descs))
		for i, fd := range descs {
			row[fd.Name] = Normalize(fd.DataTypeOID, values[i])
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func Normalize(oid uint32, v any) any {
	if v == nil {
		return nil
	}
	switch oid {
	case pgtype.Int8OID:
		return fmt.Sprint(v)
	case pgtype.Int2OID, pgtype.Int4OID:
		return integerNumber(v)
	case pgtype.Float4OID, pgtype.Float8OID:
		return floatNumber(v)
	case pgtype.NumericOID:
		return numericText(v)
	case pgtype.DateOID, pgtype.TimestampOID, pgtype.TimestamptzOID:
		return formatTime(v)
	case pgtype.BoolOID:
		if b, ok := v.(bool); ok {
			return b
		}
		return v
	default:
		switch t := v.(type) {
		case time.Time:
			return formatTS(t)
		case []byte:
			return string(t)
		default:
			return v
		}
	}
}

func integerNumber(v any) any {
	switch n := v.(type) {
	case int16:
		return int64(n)
	case int32:
		return int64(n)
	case int64:
		return n
	case int:
		return int64(n)
	default:
		return v
	}
}

func floatNumber(v any) any {
	switch n := v.(type) {
	case float32:
		return float64(n)
	case float64:
		return n
	default:
		return v
	}
}

func numericText(v any) any {
	switch n := v.(type) {
	case string:
		return n
	case pgtype.Numeric:
		if !n.Valid {
			return nil
		}
		return FormatNumeric(n)
	case *pgtype.Numeric:
		if n == nil || !n.Valid {
			return nil
		}
		return FormatNumeric(*n)
	default:
		return fmt.Sprint(v)
	}
}

// FormatNumeric keeps the scale encoded in Exp, matching node-pg's numeric strings.
func FormatNumeric(n pgtype.Numeric) string {
	if !n.Valid || n.Int == nil {
		return "0"
	}
	if n.NaN {
		return "NaN"
	}
	neg := n.Int.Sign() < 0
	digits := new(big.Int).Abs(n.Int).String()
	exp := int(n.Exp)
	var s string
	if exp >= 0 {
		s = digits + strings.Repeat("0", exp)
	} else {
		scale := -exp
		if len(digits) <= scale {
			digits = strings.Repeat("0", scale-len(digits)+1) + digits
		}
		point := len(digits) - scale
		s = digits[:point] + "." + digits[point:]
	}
	if neg {
		return "-" + s
	}
	return s
}

func formatTime(v any) any {
	switch t := v.(type) {
	case time.Time:
		return formatTS(t)
	case string:
		return t
	default:
		return fmt.Sprint(v)
	}
}

func formatTS(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05.000Z")
}

// FloatFromNumeric parses a numeric column the way the Express handlers do with parseFloat.
func FloatFromNumeric(v any) float64 {
	if v == nil {
		return 0
	}
	switch n := v.(type) {
	case float64:
		return n
	case float32:
		return float64(n)
	case int64:
		return float64(n)
	case int32:
		return float64(n)
	case string:
		f, err := strconv.ParseFloat(n, 64)
		if err != nil {
			return 0
		}
		return f
	case pgtype.Numeric:
		f, err := n.Float64Value()
		if err != nil || !f.Valid {
			return 0
		}
		return f.Float64
	default:
		f, err := strconv.ParseFloat(fmt.Sprint(n), 64)
		if err != nil {
			return 0
		}
		return f
	}
}

// ScanFloat reads a single numeric/float column, treating SQL NULL as 0.
func ScanFloat(ctx context.Context, pool *pgxpool.Pool, sql string, args ...any) (float64, error) {
	var n pgtype.Numeric
	err := pool.QueryRow(ctx, sql, args...).Scan(&n)
	if err != nil {
		if err == pgx.ErrNoRows {
			return 0, nil
		}
		return 0, err
	}
	return FloatFromNumeric(n), nil
}

// ScanCount reads count(*), which node-pg returned as a string and the handlers parseInt'd.
func ScanCount(ctx context.Context, pool *pgxpool.Pool, sql string, args ...any) (int, error) {
	var n int64
	if err := pool.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
		if err == pgx.ErrNoRows {
			return 0, nil
		}
		return 0, err
	}
	return int(n), nil
}
