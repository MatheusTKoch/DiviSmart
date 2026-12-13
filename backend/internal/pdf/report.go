package pdf

import (
	"bytes"
	"fmt"
	"math"
	"strings"

	"github.com/go-pdf/fpdf"
)

type Item struct {
	Ticker         string
	Descricao      string
	Quantidade     string
	ValorInvestido float64
}

type Data struct {
	NomeCarteira string
	DataInicial  string
	DataFinal    string
	Tipo         string
	Acoes        []Item
	Fiis         []Item
	Tesouro      []Item
}

func Render(data Data) ([]byte, error) {
	doc := fpdf.New("P", "pt", "A4", "")
	doc.SetMargins(50, 50, 50)
	doc.AddPage()
	tr := doc.UnicodeTranslatorFromDescriptor("")
	text := func(size float64, r, g, b int, style, line string) {
		doc.SetFont("Helvetica", style, size)
		doc.SetTextColor(r, g, b)
		doc.MultiCell(0, size+4, tr(line), "", "L", false)
	}
	center := func(size float64, r, g, b int, line string) {
		doc.SetFont("Helvetica", "", size)
		doc.SetTextColor(r, g, b)
		doc.MultiCell(0, size+4, tr(line), "", "C", false)
	}

	center(22, 0x1e, 0x29, 0x3b, "DiviSmart - Relatório Financeiro")
	doc.Ln(6)
	text(12, 0x64, 0x74, 0x8b, "", "Carteira: "+data.NomeCarteira)
	text(12, 0x64, 0x74, 0x8b, "", fmt.Sprintf("Período analisado: %s até %s", data.DataInicial, data.DataFinal))
	doc.Ln(8)
	y := doc.GetY()
	doc.SetDrawColor(0xe2, 0xe8, 0xf0)
	doc.Line(50, y, 545, y)
	doc.Ln(12)

	switch data.Tipo {
	case "pdf_resumo":
		text(16, 0x0f, 0x17, 0x2a, "U", "Resumo Executivo de Alocação")
		doc.Ln(6)
		totalAcoes := sum(data.Acoes)
		totalFiis := sum(data.Fiis)
		totalTesouro := sum(data.Tesouro)
		text(12, 0x33, 0x41, 0x55, "", "Total Alocado em Ações: "+FormatBRL(totalAcoes))
		text(12, 0x33, 0x41, 0x55, "", "Total Alocado em FIIs: "+FormatBRL(totalFiis))
		text(12, 0x33, 0x41, 0x55, "", "Total Alocado em Renda Fixa: "+FormatBRL(totalTesouro))
		doc.Ln(8)
		text(14, 0x33, 0x41, 0x55, "B", "Valor Total da Carteira no Período: "+FormatBRL(totalAcoes+totalFiis+totalTesouro))
	case "pdf_detalhado":
		text(16, 0x0f, 0x17, 0x2a, "U", "Detalhamento de Ativos por Classe")
		doc.Ln(6)
		if len(data.Acoes) > 0 {
			text(14, 0x3b, 0x82, 0xf6, "", "Ações")
			for _, item := range data.Acoes {
				text(11, 0x33, 0x41, 0x55, "", fmt.Sprintf("  - %s (%s) | Qtd: %s | Investido: %s", item.Ticker, item.Descricao, item.Quantidade, FormatBRL(item.ValorInvestido)))
			}
			doc.Ln(4)
		}
		if len(data.Fiis) > 0 {
			text(14, 0x10, 0xb9, 0x81, "", "Fundos Imobiliários (FIIs)")
			for _, item := range data.Fiis {
				text(11, 0x33, 0x41, 0x55, "", fmt.Sprintf("  - %s (%s) | Qtd: %s | Investido: %s", item.Ticker, item.Descricao, item.Quantidade, FormatBRL(item.ValorInvestido)))
			}
			doc.Ln(4)
		}
		if len(data.Tesouro) > 0 {
			text(14, 0xf5, 0x9e, 0x0b, "", "Renda Fixa / Tesouro Direto")
			for _, item := range data.Tesouro {
				text(11, 0x33, 0x41, 0x55, "", fmt.Sprintf("  - %s | Qtd: %s | Investido: %s", item.Descricao, item.Quantidade, FormatBRL(item.ValorInvestido)))
			}
		}
	case "pdf_fluxo":
		text(16, 0x0f, 0x17, 0x2a, "U", "Histórico de Fluxo e Aportes")
		doc.Ln(6)
		var total float64
		for _, item := range data.Acoes {
			total += item.ValorInvestido
			text(11, 0x33, 0x41, 0x55, "", fmt.Sprintf("[Compra Ação] %s - Quantidade: %s | Total: %s", item.Ticker, item.Quantidade, FormatBRL(item.ValorInvestido)))
		}
		for _, item := range data.Fiis {
			total += item.ValorInvestido
			text(11, 0x33, 0x41, 0x55, "", fmt.Sprintf("[Compra FII] %s - Quantidade: %s | Total: %s", item.Ticker, item.Quantidade, FormatBRL(item.ValorInvestido)))
		}
		for _, item := range data.Tesouro {
			total += item.ValorInvestido
			text(11, 0x33, 0x41, 0x55, "", fmt.Sprintf("[Aporte Renda Fixa] %s - Vol: %s | Total: %s", item.Descricao, item.Quantidade, FormatBRL(item.ValorInvestido)))
		}
		doc.Ln(8)
		text(13, 0x0f, 0x17, 0x2a, "", "Total de Entrada/Fluxo no Período: "+FormatBRL(total))
	}

	var buf bytes.Buffer
	if err := doc.Output(&buf); err != nil {
		return nil, err
	}
	if err := doc.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func sum(items []Item) float64 {
	var total float64
	for _, item := range items {
		total += item.ValorInvestido
	}
	return total
}

// FormatBRL matches Intl.NumberFormat("pt-BR", {style:"currency", currency:"BRL"})
// on a UTC Node process: "R$" plus a non-breaking space.
func FormatBRL(value float64) string {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		value = 0
	}
	neg := value < 0
	cents := int64(math.Round(math.Abs(value) * 100))
	reais := cents / 100
	frac := cents % 100
	body := fmt.Sprintf("%s,%02d", groupThousands(reais), frac)
	formatted := "R$\u00a0" + body
	if neg {
		return "-" + formatted
	}
	return formatted
}

func groupThousands(n int64) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	parts = append([]string{s}, parts...)
	return strings.Join(parts, ".")
}
