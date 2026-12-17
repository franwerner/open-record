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

// query is one prompt of a fixture's queries/ directory, with the record it
// must find and the records a careful reviewer would also accept.
type query struct {
	ID     string   `json:"id"`
	Level  string   `json:"level"`
	Prompt string   `json:"prompt"`
	Target string   `json:"target"`
	Also   []string `json:"also"`
}

type fixtureEntry struct {
	Target  string   `json:"target"`
	Also    []string `json:"also"`
	Queries []struct {
		Level  string `json:"level"`
		Prompt string `json:"prompt"`
	} `json:"queries"`
}

// loadQueries reads every prompt of a fixture's queries/ directory, sorted by
// target and then by level, vaguest first.
func loadQueries(dir string) ([]query, error) {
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
				ID:     strings.TrimSuffix(file.Target, ".md") + "#" + q.Level,
				Level:  q.Level,
				Prompt: q.Prompt,
				Target: file.Target,
				Also:   file.Also,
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
	sort.Slice(queries, func(i, j int) bool {
		if queries[i].Target != queries[j].Target {
			return queries[i].Target < queries[j].Target
		}
		return levelIndex(queries[i].Level) < levelIndex(queries[j].Level)
	})
	return queries, nil
}

func levelIndex(level string) int {
	for i, l := range levels {
		if l == level {
			return i
		}
	}
	return len(levels)
}

// sample keeps n targets spread evenly over the sorted targets, each with all
// its prompts; n of 0, or at least the number of targets, keeps them all.
func sample(queries []query, n int) []query {
	var targets []string
	for _, q := range queries {
		if len(targets) == 0 || targets[len(targets)-1] != q.Target {
			targets = append(targets, q.Target)
		}
	}
	if n <= 0 || n >= len(targets) {
		return queries
	}
	keep := map[string]bool{}
	for i := range n {
		keep[targets[i*len(targets)/n]] = true
	}
	var kept []query
	for _, q := range queries {
		if keep[q.Target] {
			kept = append(kept, q)
		}
	}
	return kept
}
