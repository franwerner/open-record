package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// task is one labelled code change of a fixture's tasks/ directory
// (fixtures/README.md#tasks): the files it touches, the records that govern
// it, the records a careful reviewer would also accept, and the task text,
// which is both --context and the one --question of the ranked impact and of the
// search. Literal holds the terms derived from the task text.
type task struct {
	ID      string   `json:"id"`
	Files   []string `json:"files"`
	Governs []string `json:"governs"`
	Also    []string `json:"also"`
	Task    string   `json:"task"`
	Literal []string `json:"literal"`
}

// taskFile is one file of a fixture's tasks/ directory. situation is what the
// task was written from and is never sent.
type taskFile struct {
	Files     []string `json:"files"`
	Governs   []string `json:"governs"`
	Also      []string `json:"also"`
	Situation string   `json:"situation"`
	Task      string   `json:"task"`
}

// loadTasks reads every <id>.json of a fixture's tasks/ directory, sorted by
// id. A file with no files, no governs or no task text is an error: it could
// not be graded.
func loadTasks(dir string) ([]task, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var tasks []task
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, entry.Name())) //nolint:gosec // G304: a file of the tasks directory the user named
		if err != nil {
			return nil, err
		}
		var file taskFile
		if err := json.Unmarshal(raw, &file); err != nil {
			return nil, fmt.Errorf("%s: %w", entry.Name(), err)
		}
		text := strings.TrimSpace(file.Task)
		if len(file.Files) == 0 || len(file.Governs) == 0 || text == "" {
			return nil, fmt.Errorf("%s: a task needs files, governs and task", entry.Name())
		}
		tasks = append(tasks, task{
			ID:      strings.TrimSuffix(entry.Name(), ".json"),
			Files:   file.Files,
			Governs: file.Governs,
			Also:    file.Also,
			Task:    text,
			Literal: literalTerms(text),
		})
	}
	if len(tasks) == 0 {
		return nil, fmt.Errorf("%s has no task files", dir)
	}
	sort.Slice(tasks, func(i, j int) bool { return tasks[i].ID < tasks[j].ID })
	return tasks, nil
}

// literalTerms stands in for the terms an agent would type for --literal, as
// tools/embedbench and tools/reviewbench derive them: the three longest words
// of the text with at least five letters, in the order they appear, or its
// first word when none is that long. It is a copy of reviewbench's (each tool
// is its own main package); change them together.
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
