package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/franwerner/open-record/internal/infra/jev"
	"github.com/franwerner/open-record/internal/search"
	"github.com/franwerner/open-record/internal/store"
)

// fullSearch runs the real search.Run over a copy of the store, with one
// variant's semantic hits standing in for qmd. Literal scanning, Jev's
// ranking and the serving rule are search's own, so what it serves is what
// `openrecord search` would serve if that variant were its meaning pass.
type fullSearch struct {
	repo        string
	coordinates []store.Coordinate
	forValues   []string
	collections []string
	scorer      search.Scorer
}

func newFullSearch(storeDir string, records []record, scorer search.Scorer) (*fullSearch, error) {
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
	f := &fullSearch{repo: repo, scorer: scorer, collections: []string{"specs"}}
	for component := range components {
		f.forValues = append(f.forValues, "decisions/"+component)
		f.collections = append(f.collections, "decisions-"+component)
	}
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

// Serve returns the paths search served for one query, given that variant's
// semantic hits.
func (f *fullSearch) Serve(q query, hits []ranked) ([]string, error) {
	fake := fakeQmd{dir: filepath.Join(f.repo, ".qmd"), collections: f.collections}
	for _, hit := range hits {
		fake.hits = append(fake.hits, search.Hit{File: qmdURI(hit.Path), Line: hit.Line, Snippet: hit.Text})
	}
	output, err := search.Run(search.Deps{Qmd: fake, Scorer: f.scorer, Clock: systemClock{}}, search.Request{
		For:         f.forValues,
		Coordinates: f.coordinates,
		Literal:     q.Literal,
		Semantic:    q.Semantic,
		Context:     q.Context,
		Repo:        f.repo,
		Main:        f.repo,
	})
	if err != nil {
		return nil, fmt.Errorf("search for %s: %w", q.ID, err)
	}
	served := make([]string, len(output.Records))
	for index, r := range output.Records {
		served[index] = r.Path
	}
	return served, nil
}

// qmdURI is the qmd:// address search translates back to a store path: a
// decision lives in its component's collection, a spec in "specs".
func qmdURI(path string) string {
	if rest, ok := strings.CutPrefix(path, "decisions/"); ok {
		component, inside, _ := strings.Cut(rest, "/")
		return "qmd://decisions-" + component + "/" + inside
	}
	return "qmd://specs/" + strings.TrimPrefix(path, "specs/")
}

// fakeQmd is search.Qmd answering one query with hits computed beforehand.
type fakeQmd struct {
	dir         string
	collections []string
	hits        []search.Hit
}

func (q fakeQmd) Dir() string    { return q.dir }
func (q fakeQmd) Prepare() error { return os.MkdirAll(q.dir, 0o755) }
func (fakeQmd) Probe() search.QmdStatus {
	usable := true
	return search.QmdStatus{Installed: true, Usable: &usable}
}
func (fakeQmd) DecisionsCollection(_, component string) string { return "decisions-" + component }
func (fakeQmd) SpecsCollection(string) string                  { return "specs" }
func (q fakeQmd) ListCollections() ([]string, error)           { return q.collections, nil }
func (fakeQmd) EmbedAvailable() (bool, error)                  { return true, nil }
func (q fakeQmd) Query(string, []string) ([]search.Hit, error) { return q.hits, nil }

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

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }
