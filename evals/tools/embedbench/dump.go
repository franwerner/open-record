package main

import (
	"encoding/json"
	"os"
	"sort"

	"github.com/franwerner/open-record/internal/search"
)

// queryDump is everything one query produced, so serving rules can be tried
// offline without asking Jev or the embeddings model again: what search
// served and why, Jev's score of every scoped record, and every record's rank
// and similarity in the meaning pass (the "parts" chunking the product uses).
type queryDump struct {
	ID       string             `json:"id"`
	Level    string             `json:"level,omitempty"`
	Target   []string           `json:"relevant"`
	Literal  []string           `json:"literal_terms"`
	Served   []servedDump       `json:"served"`
	Jev      map[string]float64 `json:"jev_scores"`
	Semantic []rankDump         `json:"semantic_ranking"`
}

type servedDump struct {
	Path     string `json:"path"`
	Literal  bool   `json:"literal"`
	Semantic bool   `json:"semantic"`
}

type rankDump struct {
	Path  string  `json:"path"`
	Score float64 `json:"similarity"`
}

type dumpSet struct {
	queries []queryDump
}

func newDumpSet(queries []query) *dumpSet {
	d := &dumpSet{queries: make([]queryDump, len(queries))}
	for index, q := range queries {
		d.queries[index] = queryDump{ID: q.ID, Level: q.Level, Target: q.Relevant, Literal: q.Literal}
	}
	return d
}

func (d *dumpSet) rank(index int, ranking []ranked) {
	out := make([]rankDump, len(ranking))
	for i, r := range ranking {
		out[i] = rankDump{Path: r.Path, Score: r.Score}
	}
	d.queries[index].Semantic = out
}

func (d *dumpSet) serve(index int, _ query, records []search.Record, scores map[string]float64) {
	served := make([]servedDump, len(records))
	for i, r := range records {
		served[i] = servedDump{Path: r.Path, Literal: r.Literal != nil, Semantic: r.Semantic != nil}
	}
	sort.Slice(served, func(i, j int) bool { return served[i].Path < served[j].Path })
	d.queries[index].Served = served
	d.queries[index].Jev = scores
}

func (d *dumpSet) write(path string) error {
	raw, err := json.MarshalIndent(d.queries, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o644)
}
