package scrape

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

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

func quotePreco(ctx context.Context, symbol string) (float64, error) {
	u := "https://query1.finance.yahoo.com/v8/finance/chart/" + url.PathEscape(symbol) + "?interval=1d&range=1d"
	payload, err := fetchChart(ctx, u)
	if err != nil {
		return 0, err
	}
	if len(payload.Chart.Result) == 0 || payload.Chart.Result[0].Meta.RegularMarketPrice == nil {
		return 0, fmt.Errorf("sem cotação para %s", symbol)
	}
	return *payload.Chart.Result[0].Meta.RegularMarketPrice, nil
}

func historico(ctx context.Context, symbol, inicio, fim string) ([]barra, error) {
	start, err := time.Parse("2006-01-02", inicio)
	if err != nil {
		return nil, err
	}
	end, err := time.Parse("2006-01-02", fim)
	if err != nil {
		return nil, err
	}
	u := fmt.Sprintf(
		"https://query1.finance.yahoo.com/v8/finance/chart/%s?period1=%d&period2=%d&interval=1d",
		url.PathEscape(symbol), start.UTC().Unix(), end.UTC().Unix(),
	)
	payload, err := fetchChart(ctx, u)
	if err != nil {
		return nil, err
	}
	return barrasDe(payload), nil
}

func barrasDe(payload chartPayload) []barra {
	if len(payload.Chart.Result) == 0 {
		return nil
	}
	result := payload.Chart.Result[0]
	if len(result.Indicators.Quote) == 0 {
		return nil
	}
	closes := result.Indicators.Quote[0].Close
	var out []barra
	for i, ts := range result.Timestamp {
		if i >= len(closes) || closes[i] == nil {
			continue
		}
		out = append(out, barra{
			Data:  time.Unix(ts, 0).UTC().Format("2006-01-02"),
			Close: *closes[i],
		})
	}
	return out
}

func fetchChart(ctx context.Context, rawURL string) (chartPayload, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return chartPayload{}, err
	}
	req.Header.Set("User-Agent", userAgent)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return chartPayload{}, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return chartPayload{}, err
	}
	if res.StatusCode >= 400 {
		return chartPayload{}, fmt.Errorf("yahoo status %d", res.StatusCode)
	}
	var payload chartPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return chartPayload{}, err
	}
	if payload.Chart.Error != nil {
		return chartPayload{}, fmt.Errorf("yahoo: %s", payload.Chart.Error.Description)
	}
	return payload, nil
}

func obterBeta(ctx context.Context, ticker string, agora time.Time) *float64 {
	symbol := ticker
	if len(symbol) < 3 || symbol[len(symbol)-3:] != ".SA" {
		symbol += ".SA"
	}
	inicio, fim := periodoBeta(agora, 1)
	acao, err := historico(ctx, symbol, inicio, fim)
	if err != nil {
		return nil
	}
	indice, err := historico(ctx, "^BVSP", inicio, fim)
	if err != nil || len(acao) == 0 || len(indice) == 0 {
		return nil
	}
	precosAcao, precosIndice := alinharPrecos(acao, indice)
	return betaArredondado(calcularRetornosDiarios(precosAcao), calcularRetornosDiarios(precosIndice))
}
