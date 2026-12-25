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

const cupomResourceName = "Pagamento de Cupom de Juros"

// Cupom é um pagamento de cupom já casável com o catálogo.
type Cupom struct {
	Tipo           string
	Vencimento     time.Time
	DataResgate    time.Time
	PU             string
	NomeCatalogo   string
	ValorPagamento string
}

type ckanNamedPayload struct {
	Result struct {
		MetadataModified string `json:"metadata_modified"`
		Resources        []struct {
			Name         string `json:"name"`
			Format       string `json:"format"`
			LastModified string `json:"last_modified"`
			URL          string `json:"url"`
		} `json:"resources"`
	} `json:"result"`
}

// SelecionarCupom escolhe o CSV Pagamento de Cupom de Juros no pacote de resgates.
func SelecionarCupom(body []byte) (Resource, error) {
	var payload ckanNamedPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return Resource{}, err
	}
	var best Resource
	var bestModified string
	found := false
	for _, res := range payload.Result.Resources {
		if !strings.EqualFold(strings.TrimSpace(res.Format), "CSV") {
			continue
		}
		if !strings.Contains(res.Name, cupomResourceName) {
			continue
		}
		if !found || res.LastModified > bestModified {
			found = true
			bestModified = res.LastModified
			best = Resource{URL: strings.TrimSpace(res.URL), MetadataModified: payload.Result.MetadataModified}
		}
	}
	if !found || best.URL == "" {
		return Resource{}, errors.New("ckan sem csv de cupom")
	}
	return best, nil
}

// ParseCupons lê Tipo Titulo; Vencimento do Titulo; Data Resgate; PU; Quantidade; Valor.
func ParseCupons(r io.Reader) ([]Cupom, error) {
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
		return nil, errors.New("csv de cupom vazio")
	}
	col := map[string]int{}
	for i, name := range rows[0] {
		col[strings.TrimSpace(name)] = i
	}
	need := []string{"Tipo Titulo", "Vencimento do Titulo", "Data Resgate", "PU"}
	for _, name := range need {
		if _, ok := col[name]; !ok {
			return nil, fmt.Errorf("coluna ausente: %s", name)
		}
	}
	var out []Cupom
	for _, row := range rows[1:] {
		tipo := strings.TrimSpace(cell(row, col["Tipo Titulo"]))
		venc, okV := parseData(cell(row, col["Vencimento do Titulo"]))
		resg, okR := parseData(cell(row, col["Data Resgate"]))
		pu := strings.TrimSpace(cell(row, col["PU"]))
		if tipo == "" || !okV || !okR {
			continue
		}
		valor, ok := valorCupom(pu)
		if !ok {
			continue
		}
		out = append(out, Cupom{
			Tipo:           tipo,
			Vencimento:     venc,
			DataResgate:    resg,
			PU:             pu,
			NomeCatalogo:   Nome(tipo, venc),
			ValorPagamento: valor,
		})
	}
	return out, nil
}

func valorCupom(pu string) (string, bool) {
	r, ok := money.Parse(pu)
	if !ok || r.Sign() <= 0 {
		return "", false
	}
	return money.Format(money.Round(r, 2), 2, false), true
}

// CasarCatalogo devolve o tesouroid quando Nome(tipo, vencimento) bate com descricao.
func CasarCatalogo(cupom Cupom, catalogo map[string]int) (int, bool) {
	id, ok := catalogo[cupom.NomeCatalogo]
	return id, ok
}
