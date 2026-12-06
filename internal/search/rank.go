package search

import (
	"fmt"
	"math"
	"sort"
)

// SemanticHits is how many records the meaning pass returns: the top 10
// records by their best chunk.
const SemanticHits = 10

// RankedRecord is one record the meaning pass found, scored by its best chunk,
// which also gives its Line and Text.
type RankedRecord struct {
	Path  string
	Line  int
	Text  string
	Score float64
}

// RankRecords scores every chunk by the cosine similarity of its vector to the
// query's, keeps each record's best chunk, and returns at most n records, best
// first, ties broken by path ascending. vectors[i] is the embedding of
// chunks[i]; a different number of vectors than chunks, or a vector whose
// dimension differs from the query's, is an error rather than a guess. A
// zero vector scores 0.
func RankRecords(chunks []Chunk, vectors [][]float32, query []float32, n int) ([]RankedRecord, error) {
	if len(chunks) != len(vectors) {
		return nil, fmt.Errorf("%d chunks but %d vectors", len(chunks), len(vectors))
	}
	best := map[string]int{}
	var records []RankedRecord
	for index, chunk := range chunks {
		if len(vectors[index]) != len(query) {
			return nil, fmt.Errorf("%s:%d: vector of dimension %d, query of dimension %d",
				chunk.Path, chunk.Line, len(vectors[index]), len(query))
		}
		score := cosine(query, vectors[index])
		position, seen := best[chunk.Path]
		if !seen {
			best[chunk.Path] = len(records)
			records = append(records, RankedRecord{Path: chunk.Path, Line: chunk.Line, Text: chunk.Text, Score: score})
			continue
		}
		// The first chunk with the highest score wins, so the header or the
		// earlier part is shown when two parts tie.
		if score > records[position].Score {
			records[position] = RankedRecord{Path: chunk.Path, Line: chunk.Line, Text: chunk.Text, Score: score}
		}
	}
	sort.Slice(records, func(i, j int) bool {
		if records[i].Score != records[j].Score {
			return records[i].Score > records[j].Score
		}
		return records[i].Path < records[j].Path
	})
	return records[:min(max(n, 0), len(records))], nil
}

func cosine(a, b []float32) float64 {
	var dot, normA, normB float64
	for index := range a {
		dot += float64(a[index]) * float64(b[index])
		normA += float64(a[index]) * float64(a[index])
		normB += float64(b[index]) * float64(b[index])
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}
