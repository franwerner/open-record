package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// levels are the three kinds of fixture query, from the vaguest to the most
// precise (evals/fixtures/README.md).
var levels = []string{"ambiguous", "medium", "concrete"}

// loadQueries reads either a flat queries file ({"queries": [...]}) or a
// fixture's queries/ directory, where each file names one target record and
// holds one prompt per level.
func loadQueries(path string) ([]query, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return loadFixtureQueries(path)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var file struct {
		Queries []query `json:"queries"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(file.Queries) == 0 {
		return nil, fmt.Errorf("%s has no queries", path)
	}
	return file.Queries, nil
}

// fixtureEntry is one file of a fixture's queries/ directory.
type fixtureEntry struct {
	Target  string   `json:"target"`
	Also    []string `json:"also"`
	Queries []struct {
		Level  string `json:"level"`
		Prompt string `json:"prompt"`
	} `json:"queries"`
}

// loadFixtureQueries turns every prompt into one bench query: the prompt is
// both the task Jev scores against and the query for meaning, the literal
// terms are taken from the prompt (literalTerms), and the target is the one
// relevant record. A file with no prompts yet is skipped.
func loadFixtureQueries(dir string) ([]query, error) {
	fsys := os.DirFS(dir)
	var queries []query
	err := fs.WalkDir(fsys, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(path) != ".json" {
			return err
		}
		raw, err := fs.ReadFile(fsys, path)
		if err != nil {
			return err
		}
		var file fixtureEntry
		if err := json.Unmarshal(raw, &file); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		for _, q := range file.Queries {
			queries = append(queries, query{
				ID:       strings.TrimSuffix(file.Target, ".md") + "#" + q.Level,
				Source:   "fixture",
				Context:  q.Prompt,
				Semantic: q.Prompt,
				Literal:  literalTerms(q.Prompt),
				Relevant: []string{file.Target},
				Level:    q.Level,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(queries) == 0 {
		return nil, fmt.Errorf("%s has no prompts", dir)
	}
	sort.Slice(queries, func(i, j int) bool { return queries[i].ID < queries[j].ID })
	return queries, nil
}

// literalTerms stands in for the terms an agent would type for --literal: the
// three longest words of the prompt with at least five letters, in the order
// they appear, or the prompt's first word when none is that long. It is an
// approximation; an agent picks its own.
func literalTerms(prompt string) []string {
	fields := strings.FieldsFunc(strings.ToLower(prompt), func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9')
	})
	var long []string
	seen := map[string]bool{}
	for _, field := range fields {
		if len(field) >= 5 && !seen[field] {
			seen[field] = true
			long = append(long, field)
		}
	}
	if len(long) == 0 {
		if len(fields) == 0 {
			return []string{prompt}
		}
		return fields[:1]
	}
	ranked := append([]string(nil), long...)
	sort.SliceStable(ranked, func(i, j int) bool { return len(ranked[i]) > len(ranked[j]) })
	keep := map[string]bool{}
	for _, word := range ranked[:min(3, len(ranked))] {
		keep[word] = true
	}
	var terms []string
	for _, word := range long {
		if keep[word] {
			terms = append(terms, word)
		}
	}
	return terms
}
