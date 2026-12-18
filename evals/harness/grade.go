package harness

import "sort"

// The one grader of found records (the found aspect): code, deterministic. It compares a flow's answer with
// an example's truth — which records came out, with which relation, and the outcome — and gives partial
// credit.

// Count is how many of some expected records came out.
type Count struct {
	Got int `json:"got"`
	Of  int `json:"of"`
}

// OutcomeGrade is the outcome wanted, the one given, and whether it is right.
type OutcomeGrade struct {
	Want  string `json:"want"`
	Got   string `json:"got"`
	Right bool   `json:"right"`
}

// Grade is one answer graded.
type Grade struct {
	// Pass: the outcome is right (when the truth has one) and no expected record is missing.
	Pass bool
	// Score: partial credit, from 0 to 1: expected records found, plus the outcome, over how many there are.
	Score float64
	// Found: per report column, the expected records of its relations, and how many came out.
	Found   *OMap[Count]
	Outcome *OutcomeGrade
	Missed  []string
	// Extra: records that came out and the truth neither expects nor ignores.
	Extra []string
}

// GradeAnswer grades a against the truth e, counted as rep says.
func GradeAnswer(a Answer, e Expect, rep Report) Grade {
	exp := e.Records
	came := map[string]bool{}
	for _, p := range a.Records.Keys() {
		came[p] = true
	}
	found := NewOMap[Count]()
	for _, title := range rep.Columns.Keys() {
		rels, _ := rep.Columns.Get(title)
		n := Count{}
		for _, p := range exp.Keys() {
			r, _ := exp.Get(p)
			if anyIn(r, rels) {
				n.Of++
				if came[p] {
					n.Got++
				}
			}
		}
		found.Set(title, n)
	}
	missed := []string{}
	for _, p := range exp.Keys() {
		if !came[p] {
			missed = append(missed, p)
		}
	}
	sort.Strings(missed)
	extra := []string{}
	for _, p := range a.Records.Keys() {
		if !exp.Has(p) && !contains(e.Ignore, p) {
			extra = append(extra, p)
		}
	}
	sort.Strings(extra)
	var outcome *OutcomeGrade
	if e.Outcome != nil {
		got := ""
		if a.Outcome != nil {
			got = *a.Outcome
		}
		// The outcome must rest on an expected record: the records returned with a relation it is built
		// from must include one the truth expects with such a relation.
		var basis []string
		for _, p := range a.Records.Keys() {
			r, _ := a.Records.Get(p)
			if contains(rep.OutcomeFrom, r.Relation) {
				basis = append(basis, p)
			}
		}
		rests := len(basis) == 0
		for _, p := range basis {
			if r, ok := exp.Get(p); ok && anyIn(r, rep.OutcomeFrom) {
				rests = true
			}
		}
		outcome = &OutcomeGrade{Want: *e.Outcome, Got: got, Right: got == *e.Outcome && rests}
	}
	total := exp.Len()
	earned := exp.Len() - len(missed)
	if outcome != nil {
		total++
		if outcome.Right {
			earned++
		}
	}
	score := 1.0
	if total > 0 {
		score = float64(earned) / float64(total)
	}
	return Grade{
		Pass:    (outcome == nil || outcome.Right) && len(missed) == 0,
		Score:   score,
		Found:   found,
		Outcome: outcome,
		Missed:  missed,
		Extra:   extra,
	}
}

func anyIn(xs, set []string) bool {
	for _, x := range xs {
		if contains(set, x) {
			return true
		}
	}
	return false
}
