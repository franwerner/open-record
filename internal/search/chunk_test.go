package search

import (
	"strings"
	"testing"
)

const decisionRecord = `---
title: Cache vectors on disk
description: Embeddings are cached by the hash of model and text.
status: accepted
serves:
  - specs/flow/search.md
body-hash: 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
---

## Context

Search embeds every chunk on each run.

## Decision

Cache each vector on disk.

## Alternatives

Keep them in memory.

## Consequences

A second run makes no request.
`

const specRecord = `---
title: Search
description: Finding records by meaning.
status: pending
components:
  - cli
initiated-by:
  - developer
body-hash: 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
---

## Purpose

Find the record that answers a question.

## Scenarios

### Scenario: A query finds a record

Given a store, when searching, then a record comes back.

### Scenario: No key

Given no key, when searching, then the meaning pass is skipped.
`

// lineOf is the 1-based line of the first line of raw that equals line.
func lineOf(t *testing.T, raw, line string) int {
	t.Helper()
	for index, candidate := range strings.Split(raw, "\n") {
		if candidate == line {
			return index + 1
		}
	}
	t.Fatalf("line %q not in record", line)
	return 0
}

func TestChunksOfADecisionAreItsHeaderAndEachSectionAtItsFileLine(t *testing.T) {
	chunks, err := Chunks("decisions/search/cache.md", []byte(decisionRecord))
	if err != nil {
		t.Fatal(err)
	}
	want := []Chunk{
		{
			Path: "decisions/search/cache.md", Line: 1,
			Text: "Cache vectors on disk\nEmbeddings are cached by the hash of model and text.",
		},
		{
			Path: "decisions/search/cache.md", Line: lineOf(t, decisionRecord, "## Context"),
			Text: "## Context\n\nSearch embeds every chunk on each run.",
		},
		{
			Path: "decisions/search/cache.md", Line: lineOf(t, decisionRecord, "## Decision"),
			Text: "## Decision\n\nCache each vector on disk.",
		},
		{
			Path: "decisions/search/cache.md", Line: lineOf(t, decisionRecord, "## Alternatives"),
			Text: "## Alternatives\n\nKeep them in memory.",
		},
		{
			Path: "decisions/search/cache.md", Line: lineOf(t, decisionRecord, "## Consequences"),
			Text: "## Consequences\n\nA second run makes no request.",
		},
	}
	if len(chunks) != len(want) {
		t.Fatalf("got %d chunks, want %d: %#v", len(chunks), len(want), chunks)
	}
	for index := range want {
		if chunks[index] != want[index] {
			t.Errorf("chunk %d = %#v, want %#v", index, chunks[index], want[index])
		}
	}
}

func TestChunksOfASpecAreOnePerScenarioAtItsFileLine(t *testing.T) {
	chunks, err := Chunks("specs/flow/search.md", []byte(specRecord))
	if err != nil {
		t.Fatal(err)
	}
	if len(chunks) != 4 {
		t.Fatalf("got %d chunks, want header, Purpose and two scenarios: %#v", len(chunks), chunks)
	}
	scenarios := []struct {
		heading string
		text    string
	}{
		{
			"### Scenario: A query finds a record",
			"### Scenario: A query finds a record\n\nGiven a store, when searching, then a record comes back.",
		},
		{
			"### Scenario: No key",
			"### Scenario: No key\n\nGiven no key, when searching, then the meaning pass is skipped.",
		},
	}
	for index, scenario := range scenarios {
		got := chunks[2+index]
		if got.Line != lineOf(t, specRecord, scenario.heading) || got.Text != scenario.text {
			t.Errorf("scenario chunk %d = %#v, want line %d and text %q",
				index, got, lineOf(t, specRecord, scenario.heading), scenario.text)
		}
	}
}

func TestChunksCarryNoFrontmatter(t *testing.T) {
	for _, raw := range []string{decisionRecord, specRecord} {
		chunks, err := Chunks("r.md", []byte(raw))
		if err != nil {
			t.Fatal(err)
		}
		for _, chunk := range chunks {
			for _, leaked := range []string{
				"body-hash", "0123456789abcdef", "status:", "accepted", "pending",
				"serves:", "components:", "initiated-by:", "- cli", "- developer", "---",
			} {
				if strings.Contains(chunk.Text, leaked) {
					t.Errorf("chunk at line %d carries frontmatter %q: %q", chunk.Line, leaked, chunk.Text)
				}
			}
		}
	}
}

func TestChunksCountFileLinesWithWindowsLineEndings(t *testing.T) {
	raw := strings.ReplaceAll(decisionRecord, "\n", "\r\n")
	chunks, err := Chunks("r.md", []byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := chunks[1].Line, lineOf(t, decisionRecord, "## Context"); got != want {
		t.Errorf("Context line = %d, want %d", got, want)
	}
}

func TestChunksRejectAFileWithoutFrontmatter(t *testing.T) {
	if _, err := Chunks("r.md", []byte("## Context\n\nNo frontmatter.\n")); err == nil {
		t.Fatal("want an error for a file without frontmatter")
	}
}
