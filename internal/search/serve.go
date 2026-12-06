package search

import (
	"sort"
)

// Record is one record search serves: what it is, why — a literal hit, a
// semantic hit, both, or neither (served on score alone) — and its best part,
// which every served record carries. Never a score: a
// number with no model to compare it against the next run invites a reader
// to compare noise.
type Record struct {
	Path     string    `json:"path"`
	Literal  *Literal  `json:"literal,omitempty"`
	Semantic *Semantic `json:"semantic,omitempty"`
	Part     *Part     `json:"part,omitempty"`
}

// ServingThreshold and servingFloor are the serving rule: the union of the
// top servingFloor records by score, every record scoring above the
// threshold, and every record with a literal or a semantic hit.
// ServingThreshold is exported so the development benches can name the rule
// a recorded run measured.
const (
	ServingThreshold = 0.5
	servingFloor     = 3
)

// serve applies the serving rule: the union of the top servingFloor records
// by score, every record above ServingThreshold, and every record with a
// literal or a semantic hit. Served records are ordered by score descending,
// ties broken by path ascending, each with its part when it has one;
// everything else is discarded, in path order.
func serve(scope []scopedFile, scores map[string]float64, literalHits map[string]Literal, semanticHits map[string]Semantic, parts map[string]Part) ([]Record, []string) {
	paths := make([]string, len(scope))
	for index, file := range scope {
		paths[index] = file.Path
	}

	byScore := append([]string(nil), paths...)
	sort.Slice(byScore, func(i, j int) bool {
		si, sj := scores[byScore[i]], scores[byScore[j]]
		if si != sj {
			return si > sj
		}
		return byScore[i] < byScore[j]
	})

	served := map[string]bool{}
	for index := 0; index < len(byScore) && index < servingFloor; index++ {
		served[byScore[index]] = true
	}
	for _, p := range paths {
		if scores[p] > ServingThreshold {
			served[p] = true
		}
		if _, ok := literalHits[p]; ok {
			served[p] = true
		}
		if _, ok := semanticHits[p]; ok {
			served[p] = true
		}
	}

	records := make([]Record, 0, len(served))
	for _, p := range byScore {
		if !served[p] {
			continue
		}
		record := Record{Path: p}
		if literal, ok := literalHits[p]; ok {
			value := literal
			record.Literal = &value
		}
		if semantic, ok := semanticHits[p]; ok {
			value := semantic
			record.Semantic = &value
		}
		if part, ok := parts[p]; ok {
			value := part
			record.Part = &value
		}
		records = append(records, record)
	}

	discarded := make([]string, 0, len(paths)-len(served))
	for _, p := range paths {
		if !served[p] {
			discarded = append(discarded, p)
		}
	}
	sort.Strings(discarded)

	return records, discarded
}
