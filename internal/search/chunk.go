package search

import (
	"fmt"
	"strings"

	"github.com/franwerner/open-record/internal/check"
	"github.com/franwerner/open-record/internal/frontmatter"
	"github.com/franwerner/open-record/internal/store"
)

// Chunk is one piece of a record that the meaning pass embeds on its own.
// Path is the record's store-relative path, Line the 1-based line of the
// record file the chunk starts at, and Text exactly what gets embedded.
type Chunk struct {
	Path string
	Line int
	Text string
}

// Chunks cuts a record into the pieces the meaning pass embeds, following the
// record's own structure (the "parts" variant the embedding bench chose): first
// its title and description, at line 1, then one chunk per part check.Parts
// finds in the body — a `##` section, or one `### Scenario:` of a spec — with
// its text as check.Parts gives it and its line counted in the file, not the
// body. Frontmatter never reaches a chunk, and no chunk carries a context
// prefix. raw is the whole file as stored; path is only carried into each
// chunk. A file with no frontmatter block is an error.
func Chunks(path string, raw []byte) ([]Chunk, error) {
	document, err := frontmatter.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	title, _ := document.String(store.FieldTitle)
	description, _ := document.String(store.FieldDescription)

	// Parse returns the body as the tail of the file with its line endings
	// normalised, so the lines before it are the frontmatter and the blank
	// lines after it.
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	offset := strings.Count(text[:len(text)-len(document.Body)], "\n")

	chunks := []Chunk{{Path: path, Line: 1, Text: title + "\n" + description}}
	for _, part := range check.Parts(document.Body) {
		chunks = append(chunks, Chunk{Path: path, Line: offset + part.Line, Text: part.Text})
	}
	return chunks, nil
}
