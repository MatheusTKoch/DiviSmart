package news

import (
	"bytes"
	"time"

	"github.com/mmcdole/gofeed"
)

// Item é uma notícia pronta para o INSERT atual.
type Item struct {
	Titulo string
	Resumo string
	Fonte  string
	Link   string
	Quando time.Time
}

// Parse lê um feed já baixado. O SQL de gravação fica no store.
func Parse(body []byte, fonte string) ([]Item, error) {
	parser := gofeed.NewParser()
	parsed, err := parser.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	out := make([]Item, 0, len(parsed.Items))
	for _, item := range parsed.Items {
		if item == nil || item.Link == "" {
			continue
		}
		resumo := item.Description
		if item.Content != "" && resumo == "" {
			resumo = item.Content
		}
		quando := time.Now()
		if item.PublishedParsed != nil {
			quando = *item.PublishedParsed
		}
		out = append(out, Item{
			Titulo: item.Title,
			Resumo: resumo,
			Fonte:  fonte,
			Link:   item.Link,
			Quando: quando,
		})
	}
	return out, nil
}

// Feeds é a ordem sequencial dos dois RSS.
func Feeds() []struct{ Fonte, URL string } {
	return []struct{ Fonte, URL string }{
		{Fonte: "InfoMoney", URL: "https://www.infomoney.com.br/feed/"},
		{Fonte: "G1 Economia", URL: "https://g1.globo.com/rss/g1/economia/"},
	}
}
