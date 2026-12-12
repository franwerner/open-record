package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/franwerner/open-record/internal/infra/jev"
	"github.com/franwerner/open-record/internal/search"
	"github.com/franwerner/open-record/internal/store"
)

// fullSearch runs the real search.Run over a copy of the store: the product's
// own chunking and meaning pass (through the bench's embedder, which shares
// its cache with the variants), the literal pass, Jev's ranking and the
// serving rule. It measures what `openrecord search` serves today, once per
// query; the variants are compared on their ranking alone.
type fullSearch struct {
	repo        string
	coordinates []store.Coordinate
	forValues   []string
	embedder    search.Embedder
	scorer      search.Scorer
}

func newFullSearch(storeDir string, records []record, embedder search.Embedder, scorer search.Scorer) (*fullSearch, error) {
	repo, err := os.MkdirTemp("", "embedbench-repo-*")
	if err != nil {
		return nil, err
	}
	if err := os.CopyFS(filepath.Join(repo, store.Root), os.DirFS(storeDir)); err != nil {
		return nil, err
	}
	components := map[string]bool{}
	for _, r := range records {
		segments := strings.Split(r.Path, "/")
		if segments[0] == "decisions" {
			components[segments[1]] = true
		}
	}
	f := &fullSearch{repo: repo, embedder: embedder, scorer: scorer}
	for component := range components {
		f.forValues = append(f.forValues, "decisions/"+component)
	}
	sort.Strings(f.forValues)
	f.forValues = append(f.forValues, "specs")
	for _, value := range f.forValues {
		coordinate, err := store.ParseCoordinate(value)
		if err != nil {
			return nil, err
		}
		f.coordinates = append(f.coordinates, coordinate)
	}
	return f, nil
}

func (f *fullSearch) Close() { os.RemoveAll(f.repo) } //nolint:errcheck,gosec // best-effort removal of a temporary directory

// Serve returns the paths search served for one query.
func (f *fullSearch) Serve(q query) ([]string, error) {
	records, err := f.ServeRecords(q)
	if err != nil {
		return nil, err
	}
	served := make([]string, len(records))
	for index, r := range records {
		served[index] = r.Path
	}
	return served, nil
}

// ServeRecords returns the records search served for one query, each with
// the literal and semantic hits that earned it.
func (f *fullSearch) ServeRecords(q query) ([]search.Record, error) {
	output, err := search.Run(search.Deps{Embedder: f.embedder, Scorer: f.scorer, Clock: systemClock{}}, search.Request{
		For:         f.forValues,
		Coordinates: f.coordinates,
		Literal:     q.Literal,
		Questions:   []string{q.Semantic},
		Context:     q.Context,
		Repo:        f.repo,
		Main:        f.repo,
	})
	if err != nil {
		return nil, fmt.Errorf("search for %s: %w", q.ID, err)
	}
	return output.Records, nil
}

// memoScorer is search.Scorer over Jev, asking once per context: Jev's
// scores do not depend on the variant, so every variant reuses them.
type memoScorer struct {
	client jev.Client
	mu     sync.Mutex
	cache  map[string]map[string]float64
	Calls  int
}

func (s *memoScorer) Score(contextText string, items []search.Item) (map[string]float64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if scores, ok := s.cache[contextText]; ok {
		return scores, nil
	}
	jevItems := make([]jev.Item, len(items))
	for index, item := range items {
		jevItems[index] = jev.Item{Path: item.Path, Title: item.Title, Description: item.Description}
	}
	scores, err := s.client.Score(context.Background(), contextText, jevItems)
	if err != nil {
		return nil, err
	}
	if s.cache == nil {
		s.cache = map[string]map[string]float64{}
	}
	s.cache[contextText] = scores
	s.Calls++
	return scores, nil
}

func (*memoScorer) Model() string { return jev.Model }

// scores is what Jev answered for one context, or nil when it was never asked.
func (s *memoScorer) scores(contextText string) map[string]float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cache[contextText]
}

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }
