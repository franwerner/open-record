package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/franwerner/open-record/internal/frontmatter"
)

// record is one record of the bench's store: its store-relative path, what
// kind it is, its frontmatter's title and description, the raw file and its
// body, and the 1-based line of the file its body starts at.
type record struct {
	Path        string
	Kind        string // "decision", or the spec's type: "flow", "process", ...
	Title       string
	Description string
	Raw         string
	Body        string
	BodyLine    int
}

// loadRecords reads every record under a store's decisions/ and specs/,
// indexes excluded, in path order.
func loadRecords(storeDir string) ([]record, error) {
	fsys := os.DirFS(storeDir)
	var records []record
	for _, root := range []string{"decisions", "specs"} {
		err := fs.WalkDir(fsys, root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() || filepath.Ext(path) != ".md" || entry.Name() == "INDEX.md" {
				return nil
			}
			raw, err := fs.ReadFile(fsys, path)
			if err != nil {
				return err
			}
			document, err := frontmatter.Parse(raw)
			if err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			title, _ := document.String("title")
			description, _ := document.String("description")
			text := strings.ReplaceAll(string(raw), "\r\n", "\n")
			records = append(records, record{
				Path:        path,
				Kind:        kindOf(path),
				Title:       title,
				Description: description,
				Raw:         text,
				Body:        document.Body,
				BodyLine:    bodyLine(text, document.Body),
			})
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Slice(records, func(i, j int) bool { return records[i].Path < records[j].Path })
	return records, nil
}

// kindOf reads a record's kind from its path: decisions/... is a decision,
// specs/<type>/... a spec of that type.
func kindOf(path string) string {
	segments := strings.Split(path, "/")
	if segments[0] == "decisions" || len(segments) < 2 {
		return "decision"
	}
	return segments[1]
}

// bodyLine is the 1-based line of the file the body starts at: the body is
// the file's tail, so it starts after every line before that tail.
func bodyLine(raw, body string) int {
	start := strings.LastIndex(raw, body)
	if body == "" || start < 0 {
		return 1
	}
	return strings.Count(raw[:start], "\n") + 1
}
