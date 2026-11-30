package cli

import (
	"context"

	"github.com/franwerner/open-record/internal/infra/clock"
	"github.com/franwerner/open-record/internal/infra/jev"
	"github.com/franwerner/open-record/internal/infra/qmd"
	"github.com/franwerner/open-record/internal/search"
)

// searchDeps wires the search feature's ports: qmd over this project's
// runtime, Jev with the key already read, and the wall clock.
func searchDeps(rt qmd.Runtime, client jev.Client) search.Deps {
	return search.Deps{Qmd: qmdSearch{rt: rt}, Scorer: jevScorer{client: client}, Clock: clock.System{}}
}

// reviewDeps wires the only port the review use cases need: the wall clock.
func reviewDeps() search.Deps {
	return search.Deps{Clock: clock.System{}}
}

// qmdSearch is search.Qmd over the qmd binary, run in rt.
type qmdSearch struct {
	rt qmd.Runtime
}

func (q qmdSearch) Dir() string    { return q.rt.Dir }
func (q qmdSearch) Prepare() error { return q.rt.Prepare() }

func (q qmdSearch) Probe() search.QmdStatus {
	status := qmd.Probe(q.rt)
	return search.QmdStatus{Installed: status.Installed, Usable: status.Usable}
}

func (qmdSearch) DecisionsCollection(project, component string) string {
	return qmd.DecisionsCollection(project, component)
}

func (qmdSearch) SpecsCollection(project string) string { return qmd.SpecsCollection(project) }

func (q qmdSearch) ListCollections() ([]string, error) { return qmd.ListCollections(q.rt) }

func (q qmdSearch) EmbedAvailable() (bool, error) {
	capabilities, err := qmd.ReadCapabilities(q.rt)
	return capabilities.Embed.Available, err
}

func (q qmdSearch) Query(semantic string, collections []string) ([]search.Hit, error) {
	raw, err := qmd.Query(semantic, collections, q.rt)
	if err != nil {
		return nil, err
	}
	hits := make([]search.Hit, len(raw))
	for index, hit := range raw {
		hits[index] = search.Hit{File: hit.File, Line: hit.Line, Snippet: hit.Snippet}
	}
	return hits, nil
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
