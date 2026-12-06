package search

import (
	"reflect"
	"testing"
)

func TestRankRecordsScoresEachRecordByItsBestChunk(t *testing.T) {
	chunks := []Chunk{
		{Path: "a.md", Line: 1, Text: "a header"},
		{Path: "a.md", Line: 7, Text: "a best"},
		{Path: "b.md", Line: 1, Text: "b header"},
	}
	vectors := [][]float32{{0, 1}, {1, 0}, {1, 1}}
	got, err := RankRecords(chunks, vectors, []float32{1, 0}, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d records, want 2: %#v", len(got), got)
	}
	if got[0].Path != "a.md" || got[0].Line != 7 || got[0].Text != "a best" || got[0].Score < 0.999 {
		t.Errorf("first = %#v, want a.md by its chunk at line 7 with score 1", got[0])
	}
	if got[1].Path != "b.md" || got[1].Line != 1 || got[1].Score < 0.70 || got[1].Score > 0.71 {
		t.Errorf("second = %#v, want b.md with score ~0.707", got[1])
	}
}

func TestRankRecordsOrdersByScoreThenPath(t *testing.T) {
	chunks := []Chunk{
		{Path: "c.md", Line: 1},
		{Path: "b.md", Line: 1},
		{Path: "a.md", Line: 1},
		{Path: "d.md", Line: 1},
	}
	vectors := [][]float32{{1, 0}, {1, 0}, {0, 1}, {2, 0}}
	got, err := RankRecords(chunks, vectors, []float32{1, 0}, 10)
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, record := range got {
		paths = append(paths, record.Path)
	}
	if want := []string{"b.md", "c.md", "d.md", "a.md"}; !reflect.DeepEqual(paths, want) {
		t.Errorf("order = %v, want %v", paths, want)
	}
}

func TestRankRecordsReturnsAtMostN(t *testing.T) {
	chunks := []Chunk{{Path: "a.md"}, {Path: "b.md"}, {Path: "c.md"}}
	vectors := [][]float32{{1, 0}, {1, 1}, {0, 1}}
	got, err := RankRecords(chunks, vectors, []float32{1, 0}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Path != "a.md" || got[1].Path != "b.md" {
		t.Errorf("got %#v, want a.md and b.md", got)
	}
}

func TestRankRecordsOfNothingIsEmpty(t *testing.T) {
	got, err := RankRecords(nil, nil, []float32{1, 0}, SemanticHits)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("got %#v, want nothing", got)
	}
}

func TestRankRecordsRejectsMismatchedLengths(t *testing.T) {
	chunks := []Chunk{{Path: "a.md"}, {Path: "b.md"}}
	if _, err := RankRecords(chunks, [][]float32{{1, 0}}, []float32{1, 0}, 10); err == nil {
		t.Error("want an error when chunks and vectors differ in number")
	}
	if _, err := RankRecords(chunks[:1], [][]float32{{1, 0, 0}}, []float32{1, 0}, 10); err == nil {
		t.Error("want an error when a vector and the query differ in dimension")
	}
}

func TestSemanticHitsIsTwenty(t *testing.T) {
	if SemanticHits != 20 {
		t.Errorf("SemanticHits = %d, want 20", SemanticHits)
	}
}
