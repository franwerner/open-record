package main

import (
	"sort"
	"strconv"
	"strings"

	"github.com/franwerner/open-record/internal/search"
)

// query is one labelled bench query: the task as an agent would describe it
// (Context, sent to Jev), the short query for meaning (Semantic, given to
// search as its one --question), the literal
// terms, and the records that should govern the work (Relevant).
type query struct {
	ID       string   `json:"id"`
	Source   string   `json:"source"`
	Context  string   `json:"context"`
	Semantic string   `json:"semantic"`
	Literal  []string `json:"literal"`
	Relevant []string `json:"relevant"`
	// Level is "ambiguous", "medium" or "concrete" for a fixture query, empty
	// for the older flat list.
	Level string `json:"level,omitempty"`
}

// ranked is a record with the score and line of its best chunk.
type ranked struct {
	Path  string
	Score float64
	Line  int
	Text  string
}

// scoredChunk is a chunk with its similarity to one query.
type scoredChunk struct {
	chunk
	Score float64
}

// scoreChunks scores every chunk against a query vector, best first; ties
// keep record path order so a run is reproducible.
func scoreChunks(chunks []chunk, vectors [][]float32, queryVector []float32) []scoredChunk {
	scored := make([]scoredChunk, len(chunks))
	for index, c := range chunks {
		scored[index] = scoredChunk{chunk: c, Score: cosine(queryVector, vectors[index])}
	}
	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].Score != scored[j].Score {
			return scored[i].Score > scored[j].Score
		}
		return scored[i].Record < scored[j].Record
	})
	return scored
}

// rankRecords ranks records by their best chunk.
func rankRecords(scored []scoredChunk) []ranked {
	seen := map[string]bool{}
	var records []ranked
	for _, c := range scored {
		if seen[c.Record] {
			continue
		}
		seen[c.Record] = true
		records = append(records, ranked{Path: c.Record, Score: c.Score, Line: c.Line, Text: c.Text})
	}
	return records
}

// topFragmentRecords is what search counts as semantic hits: the records
// among the n best chunks, each with its best chunk, best first.
func topFragmentRecords(scored []scoredChunk, n int) []ranked {
	return rankRecords(scored[:min(n, len(scored))])
}

// rankOf is each relevant record's 1-based rank, 0 when it is not ranked.
func rankOf(records []ranked, relevant []string) []int {
	position := map[string]int{}
	for index, r := range records {
		position[r.Path] = index + 1
	}
	ranks := make([]int, len(relevant))
	for index, path := range relevant {
		ranks[index] = position[path]
	}
	return ranks
}

// recallAt is the share of relevant records ranked within the first k.
func recallAt(ranks []int, k int) float64 {
	if len(ranks) == 0 {
		return 0
	}
	found := 0
	for _, rank := range ranks {
		if rank > 0 && rank <= k {
			found++
		}
	}
	return float64(found) / float64(len(ranks))
}

// reciprocalRank is 1 over the rank of the first relevant record, 0 when
// none is ranked.
func reciprocalRank(ranks []int) float64 {
	best := 0
	for _, rank := range ranks {
		if rank > 0 && (best == 0 || rank < best) {
			best = rank
		}
	}
	if best == 0 {
		return 0
	}
	return 1 / float64(best)
}

// recallIn is the share of relevant records present in a set of paths.
func recallIn(paths []string, relevant []string) float64 {
	if len(relevant) == 0 {
		return 0
	}
	present := map[string]bool{}
	for _, path := range paths {
		present[path] = true
	}
	found := 0
	for _, path := range relevant {
		if present[path] {
			found++
		}
	}
	return float64(found) / float64(len(relevant))
}

// result is one variant's outcome on one query.
type result struct {
	Ranks       []int
	Recall3     float64
	Recall5     float64
	RR          float64
	HitRecall   float64 // relevant records among the semantic hits (top 20 chunks)
	Hits        int     // records among the semantic hits
	ServeRecall float64 // relevant records the full search served; -1 when not run
	Served      int
}

func evaluate(records []ranked, hits []ranked, relevant []string) result {
	ranks := rankOf(records, relevant)
	hitPaths := make([]string, len(hits))
	for index, hit := range hits {
		hitPaths[index] = hit.Path
	}
	return result{
		Ranks:       ranks,
		Recall3:     recallAt(ranks, 3),
		Recall5:     recallAt(ranks, 5),
		RR:          reciprocalRank(ranks),
		HitRecall:   recallIn(hitPaths, relevant),
		Hits:        len(hits),
		ServeRecall: -1,
	}
}

// formatRanks prints ranks as "1, 4, -" with "-" for a record never ranked.
func formatRanks(ranks []int) string {
	parts := make([]string, len(ranks))
	for index, rank := range ranks {
		if rank == 0 {
			parts[index] = "-"
		} else {
			parts[index] = strconv.Itoa(rank)
		}
	}
	return strings.Join(parts, ", ")
}

// served is what search served for one query, split by the source that put
// each record there: a record with neither a literal nor a semantic hit was
// served for Jev's score alone (the top 3, or above the threshold).
type served struct {
	Recall       float64
	Total        int
	JevOnly      int
	LiteralOnly  int
	SemanticOnly int
	Several      int // a literal and a semantic hit
}

func breakdown(records []search.Record, relevant []string) served {
	out := served{Total: len(records)}
	paths := make([]string, len(records))
	for index, r := range records {
		paths[index] = r.Path
		switch {
		case r.Literal != nil && r.Semantic != nil:
			out.Several++
		case r.Literal != nil:
			out.LiteralOnly++
		case r.Semantic != nil:
			out.SemanticOnly++
		default:
			out.JevOnly++
		}
	}
	out.Recall = recallIn(paths, relevant)
	return out
}
