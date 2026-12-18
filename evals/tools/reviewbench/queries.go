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

// query is one prompt of a fixture's queries/ directory: the task, both
// --context and the one --question of the search, its literal terms, the record it
// must find and the records a careful reviewer would also accept.
type query struct {
	ID      string
	Level   string
	Prompt  string
	Literal []string
	Target  string
	Also    []string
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

// loadQueries turns every prompt of a fixture's queries/ directory into one
// query, sorted by ID. A file with no prompts yet is skipped.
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
				ID:      strings.TrimSuffix(file.Target, ".md") + "#" + q.Level,
				Level:   q.Level,
				Prompt:  q.Prompt,
				Literal: literalTerms(q.Prompt),
				Target:  file.Target,
				Also:    file.Also,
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

// literalTerms stands in for the terms an agent would type for --literal, as
// evals/tools/embedbench derives them: the three longest words of the prompt with
// at least five letters, in the order they appear, or the prompt's first word
// when none is that long.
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
