package governance

import (
	"reflect"
	"testing"

	"github.com/franwerner/open-record/internal/store"
)

func TestLiteralMatchesReportsOneMatchPerFile(t *testing.T) {
	repo := governedStore(t)
	writeRecord(t, repo, "decisions/api/data/eviction.md", store.Record{
		Title: "t", Description: "d", Status: "accepted",
		Body: "## Context\n\nThe LRU fills up.\n\n## Decision\n\nEvict the lru by age.\n\n## Alternatives\n\nx\n\n## Consequences\n\nx\n",
	})

	coordinate, err := store.ParseCoordinate("decisions/api/data")
	if err != nil {
		t.Fatal(err)
	}
	matches, err := LiteralMatches(repo, coordinate, "lru")
	if err != nil {
		t.Fatal(err)
	}
	want := []Match{{Path: "decisions/api/data/eviction.md", Kind: store.EntryRecord, Line: 10, Text: "The LRU fills up.", Hits: 2}}
	if !reflect.DeepEqual(matches, want) {
		t.Errorf("matches = %#v, want %#v", matches, want)
	}
}

func TestLiteralMatchesFindsNothingAsAnEmptyList(t *testing.T) {
	repo := governedStore(t)
	matches, err := LiteralMatches(repo, store.Coordinate{Kind: store.Specs}, "no such words")
	if err != nil {
		t.Fatal(err)
	}
	if matches == nil || len(matches) != 0 {
		t.Errorf("matches = %#v, want an empty, non-nil list", matches)
	}
}
