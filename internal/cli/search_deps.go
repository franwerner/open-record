package cli

import (
	"context"

	"github.com/franwerner/open-record/internal/infra/clock"
	"github.com/franwerner/open-record/internal/infra/embeddings"
	"github.com/franwerner/open-record/internal/infra/jev"
	"github.com/franwerner/open-record/internal/search"
)

// searchDeps wires the search feature's ports: the embeddings client and
// Jev, each with the key already read, and the wall clock.
func searchDeps(embedder embeddings.Client, client jev.Client) search.Deps {
	return search.Deps{Embedder: embeddingsSearch{client: embedder}, Scorer: jevScorer{client: client}, Clock: clock.System{}}
}

// reviewDeps wires the only port the review use cases need: the wall clock.
func reviewDeps() search.Deps {
	return search.Deps{Clock: clock.System{}}
}

// embeddingsSearch is search.Embedder over the embeddings client, which
// writes every vector it receives into its cache.
type embeddingsSearch struct {
	client embeddings.Client
}

func (e embeddingsSearch) Embed(texts []string) ([][]float32, error) {
	return e.client.Embed(context.Background(), texts)
}

// jevScorer is search.Scorer over the Jev client.
type jevScorer struct {
	client jev.Client
}

func (s jevScorer) Score(contextText string, items []search.Item) (map[string]float64, error) {
	jevItems := make([]jev.Item, len(items))
	for index, item := range items {
		jevItems[index] = jev.Item{Path: item.Path, Title: item.Title, Description: item.Description}
	}
	return s.client.Score(context.Background(), contextText, jevItems)
}

func (jevScorer) Model() string { return jev.Model }
