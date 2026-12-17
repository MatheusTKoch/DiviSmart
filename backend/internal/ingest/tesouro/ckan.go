package tesouro

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"divismart/backend/internal/money"
)

// Titulo é uma linha única da data-base escolhida.
type Titulo struct {
	Descricao  string
	Minimo     string
	Vencimento time.Time
	Taxa       string
	Indexador  *string
}

// ErroDuplicado impede a transação. O nome repetido fica na mensagem.
type ErroDuplicado struct{ Nome string }

func (e *ErroDuplicado) Error() string {
	return "nome duplicado: " + e.Nome
}

// Resource é o CSV escolhido no pacote CKAN.
type Resource struct {
	URL              string
	MetadataModified string
}

type ckanPayload struct {
	Result struct {
		MetadataModified string `json:"metadata_modified"`
		Resources        []struct {
			Format       string `json:"format"`
			LastModified string `json:"last_modified"`
			URL          string `json:"url"`
		} `json:"resources"`
	} `json:"result"`
}

// SelecionarResource escolhe o CSV de maior last_modified. O ETag da fonte é metadata_modified.
func SelecionarResource(body []byte) (Resource, error) {
	var payload ckanPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return Resource{}, err
	}
	var best string
	var bestURL string
	found := false
	for _, res := range payload.Result.Resources {
		if !strings.EqualFold(strings.TrimSpace(res.Format), "CSV") {
			continue
		}
		if !found || res.LastModified > best {
			found = true
			best = res.LastModified
			bestURL = strings.TrimSpace(res.URL)
		}
	}
	if !found || bestURL == "" {
		return Resource{}, errors.New("ckan sem csv")
	}
	return Resource{URL: bestURL, MetadataModified: payload.Result.MetadataModified}, nil
}

// Linha é uma linha crua ainda não filtrada pela data-base.
type Linha struct {
	Tipo       string
	Vencimento time.Time
	DataBase   time.Time
	Taxa       string
	PU         string
}

// ParseCSV lê o CSV do Tesouro Transparente (UTF-8, BOM, separador ;).
func ParseCSV(r io.Reader) ([]Linha, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	reader := csv.NewReader(bytes.NewReader(raw))
	reader.Comma = ';'
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, errors.New("csv do tesouro vazio")
	}
	col := map[string]int{}
	for i, name := range rows[0] {
		col[strings.TrimSpace(name)] = i
	}
	need := []string{
		"Tipo Titulo", "Data Vencimento", "Data Base",
		"Taxa Compra Manha", "Taxa Venda Manha",
		"PU Compra Manha", "PU Venda Manha", "PU Base Manha",
	}
	for _, name := range need {
		if _, ok := col[name]; !ok {
			return nil, fmt.Errorf("coluna ausente: %s", name)
		}
	}
	var out []Linha
	for _, row := range rows[1:] {
		venc, okV := parseData(cell(row, col["Data Vencimento"]))
		base, okB := parseData(cell(row, col["Data Base"]))
		if !okV || !okB {
			continue
		}
		out = append(out, Linha{
			Tipo:       strings.TrimSpace(cell(row, col["Tipo Titulo"])),
			Vencimento: venc,
			DataBase:   base,
			Taxa:       strings.TrimSpace(cell(row, col["Taxa Compra Manha"])),
			PU:         strings.TrimSpace(cell(row, col["PU Compra Manha"])),
		})
	}
	return out, nil
}

func cell(row []string, i int) string {
	if i < 0 || i >= len(row) {
		return ""
	}
	return row[i]
}

func parseData(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	cut := s
	if i := strings.IndexAny(s, " T"); i > 0 {
		cut = s[:i]
	}
	for _, layout := range []string{"2006-01-02", "02/01/2006"} {
		t, err := time.Parse(layout, cut)
		if err == nil {
			return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), true
		}
	}
	return time.Time{}, false
}

// Lote é a data-base escolhida e os títulos únicos.
type Lote struct {
	DataBase time.Time
	Titulos  []Titulo
}

// Preparar fica com a maior data-base válida. Nome repetido não produz lote.
func Preparar(linhas []Linha) (Lote, error) {
	var max time.Time
	var validas []Linha
	for _, ln := range linhas {
		pu, ok := money.Parse(ln.PU)
		if !ok || pu.Sign() <= 0 || ln.Vencimento.IsZero() || ln.Tipo == "" {
			continue
		}
		validas = append(validas, ln)
		if ln.DataBase.After(max) {
			max = ln.DataBase
		}
	}
	if max.IsZero() {
		return Lote{}, errors.New("tesouro sem data base")
	}
	var lote Lote
	lote.DataBase = max
	vistos := map[string]struct{}{}
	for _, ln := range validas {
		if !ln.DataBase.Equal(max) {
			continue
		}
		minimo, ok := MinimoPU(ln.PU)
		if !ok {
			continue
		}
		taxa, ok := Taxa(ln.Taxa)
		if !ok {
			continue
		}
		nome := Nome(ln.Tipo, ln.Vencimento)
		if _, dup := vistos[nome]; dup {
			return Lote{}, &ErroDuplicado{Nome: nome}
		}
		vistos[nome] = struct{}{}
		lote.Titulos = append(lote.Titulos, Titulo{
			Descricao:  nome,
			Minimo:     minimo,
			Vencimento: ln.Vencimento,
			Taxa:       taxa,
			Indexador:  Indexador(ln.Tipo),
		})
	}
	if len(lote.Titulos) == 0 {
		return Lote{}, errors.New("tesouro sem titulos")
	}
	return lote, nil
}

// Aplicar só abre a transação quando o lote é único.
func Aplicar(linhas []Linha, begin func(Lote) error) error {
	lote, err := Preparar(linhas)
	if err != nil {
		return err
	}
	return begin(lote)
}
