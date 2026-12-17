package yahoo

import (
	"encoding/json"
	"fmt"
	"net/url"
	"time"
)

const ChromeUA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"

type chartPayload struct {
	Chart struct {
		Result []struct {
			Meta struct {
				RegularMarketPrice *float64 `json:"regularMarketPrice"`
			} `json:"meta"`
			Timestamp  []int64 `json:"timestamp"`
			Indicators struct {
				Quote []struct {
					Close []*float64 `json:"close"`
				} `json:"quote"`
			} `json:"indicators"`
		} `json:"result"`
		Error *struct {
			Description string `json:"description"`
		} `json:"error"`
	} `json:"chart"`
}

// Bar é um fechamento diário do gráfico.
type Bar struct {
	Data  string
	Close float64
}

// URL monta o gráfico diário com o símbolo escapado no path.
func URL(symbol, rng string) string {
	return "https://query1.finance.yahoo.com/v8/finance/chart/" + url.PathEscape(symbol) + "?interval=1d&range=" + url.QueryEscape(rng)
}

// Parse lê o JSON do chart. price é regularMarketPrice, quando vier.
func Parse(body []byte) (price *float64, bars []Bar, err error) {
	var payload chartPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, nil, err
	}
	if payload.Chart.Error != nil {
		return nil, nil, fmt.Errorf("yahoo: %s", payload.Chart.Error.Description)
	}
	return priceDe(payload), barrasDe(payload), nil
}

func priceDe(payload chartPayload) *float64 {
	if len(payload.Chart.Result) == 0 {
		return nil
	}
	return payload.Chart.Result[0].Meta.RegularMarketPrice
}

func barrasDe(payload chartPayload) []Bar {
	if len(payload.Chart.Result) == 0 {
		return nil
	}
	result := payload.Chart.Result[0]
	if len(result.Indicators.Quote) == 0 {
		return nil
	}
	closes := result.Indicators.Quote[0].Close
	var out []Bar
	for i, ts := range result.Timestamp {
		if i >= len(closes) || closes[i] == nil {
			continue
		}
		out = append(out, Bar{
			Data:  time.Unix(ts, 0).UTC().Format("2006-01-02"),
			Close: *closes[i],
		})
	}
	return out
}
