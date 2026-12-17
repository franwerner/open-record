package flows

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/franwerner/open-record/evals/harness"
	"github.com/franwerner/open-record/evals/harness/fakeclaude"
)

func load(t *testing.T) *harness.Benchmark {
	t.Helper()
	b, err := harness.Load("draft-review", harness.Cases())
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// trials33 are the answers task 33 measured (evals/provenance/draft-review/answers-33.json), as trials.
func trials33(t *testing.T) []harness.Trial {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(harness.Evals(), "provenance", "draft-review", "answers-33.json"))
	if err != nil {
		t.Fatal(err)
	}
	var answers []struct {
		ID      string                  `json:"id"`
		Variant string                  `json:"variant"`
		Run     int                     `json:"run"`
		Sec     float64                 `json:"sec"`
		Tok     [3]float64              `json:"tok"`
		Scope   float64                 `json:"scope"`
		Picked  []string                `json:"picked"`
		Found   *harness.OMap[[]string] `json:"found"`
	}
	if err := json.Unmarshal(raw, &answers); err != nil {
		t.Fatal(err)
	}
	out := make([]harness.Trial, len(answers))
	for i, x := range answers {
		records := harness.NewOMap[harness.Relation]()
		for _, p := range x.Found.Keys() {
			r, _ := x.Found.Get(p)
			why := r[1]
			records.Set(p, harness.Relation{Relation: r[0], Why: &why})
		}
		meta := harness.NewOMap[float64]()
		meta.Set("scope", x.Scope)
		meta.Set("read in full", float64(len(x.Picked)))
		o := outcome(records)
		out[i] = harness.Trial{
			Variant: x.Variant, Case: x.ID, Trial: x.Run, Sec: &x.Sec, Tok: &x.Tok,
			Answer: &harness.Answer{Records: records, Outcome: &o, Meta: meta},
		}
	}
	return out
}

func row(found, covered, edit, nw, extra, clash int) map[string]harness.Cell {
	return map[string]harness.Cell{
		"finds the record": harness.Of(found, 34),
		"clashes":          harness.Of(clash, 14),
		"covered":          harness.Of(covered, 16),
		"edit":             harness.Of(edit, 18),
		"new":              harness.Of(nw, 14),
		"extra":            harness.Got(extra),
	}
}

func cells(s harness.Summary, label string) *harness.OMap[harness.Cell] {
	for _, r := range s.Rows {
		if r.Label == label {
			return r.Cells
		}
	}
	return nil
}

func notPass(c *harness.OMap[harness.Cell]) map[string]harness.Cell {
	out := map[string]harness.Cell{}
	for _, k := range c.Keys() {
		if !strings.HasPrefix(k, "pass") {
			out[k], _ = c.Get(k)
		}
	}
	return out
}

// The shared grader and report, reading evals/cases/conversational/draft-review.yaml, give task 33's table
// from the answers task 33 measured: the numbers its score.py and same_type.py printed.
func TestTheSharedGraderGivesTask33sTable(t *testing.T) {
	s, err := harness.Summarize(load(t), draftReview{}, trials33(t))
	if err != nil {
		t.Fatal(err)
	}
	for label, want := range map[string]map[string]harness.Cell{
		"filter":         row(30, 12, 18, 14, 1, 4),
		"all":            row(34, 16, 17, 9, 10, 7),
		"all, same type": row(34, 16, 18, 13, 4, 4),
	} {
		if got := notPass(cells(s, label)); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %v, want %v", label, got, want)
		}
	}
	if s.Errors != 0 {
		t.Errorf("%d errors", s.Errors)
	}
	filter, _ := s.Stats.Get("filter")
	if m, _ := filter.Get("max sec"); m != 23 {
		t.Errorf("max sec %v", m)
	}
}

func TestPassAtKCountsACasePassedInAnyTrial(t *testing.T) {
	s, err := harness.Summarize(load(t), draftReview{}, trials33(t))
	if err != nil {
		t.Fatal(err)
	}
	filter := cells(s, "filter")
	at, _ := filter.Get("pass@k")
	every, _ := filter.Get("pass^k")
	per, _ := filter.Get("pass per trial")
	if at.Got < every.Got || *at.Of != 24 || *per.Of != 48 {
		t.Errorf("pass@k %v, pass^k %v, per trial %v", at, every, per)
	}
}

func TestAnErroredTrialCountsInNoColumn(t *testing.T) {
	broken := trials33(t)
	for i := range broken {
		msg := "session ended"
		broken[i].Answer, broken[i].Error = nil, &msg
	}
	s, err := harness.Summarize(load(t), draftReview{}, broken)
	if err != nil {
		t.Fatal(err)
	}
	if s.Errors != 96 {
		t.Errorf("%d errors", s.Errors)
	}
	for _, r := range s.Rows {
		if c, _ := r.Cells.Get("finds the record"); c.Got != 0 {
			t.Errorf("%s: %v", r.Label, c)
		}
	}
}

func firstJob(t *testing.T, b *harness.Benchmark, id string) harness.Job {
	t.Helper()
	for _, j := range harness.Jobs(b, 1, nil) {
		if j.Case.ID == id {
			return j
		}
	}
	t.Fatalf("no job of %s", id)
	return harness.Job{}
}

func TestATrialWhoseSessionFailsKeepsTheError(t *testing.T) {
	b := load(t)
	fakeclaude.Exit(t)
	tr := harness.RunTrial(b, draftReview{}, firstJob(t, b, "c02"), func(harness.SessionOptions) []string { return fakeclaude.Argv() })
	if tr.Case != "c02" || tr.Answer != nil || tr.Error == nil || !strings.Contains(*tr.Error, "session ended") {
		t.Fatalf("%+v", tr)
	}
	if !reflect.DeepEqual(tr.Transcript, [][]harness.Turn{{}}) {
		t.Errorf("transcript %v", tr.Transcript)
	}
}

func TestATrialAnsweredByASessionGivesTheFlowsAnswer(t *testing.T) {
	b := load(t)
	job := firstJob(t, b, "c02")
	all, err := harness.FixtureRecords("shop", "shopfront")
	if err != nil {
		t.Fatal(err)
	}
	folder := harness.FieldString(job.Case.Input, "folder")
	var judged []map[string]any
	for _, r := range all {
		if harness.Group(r.Path) != folder {
			continue
		}
		rel := "no"
		if strings.HasSuffix(r.Path, "transactional-email-provider.md") {
			rel = "covers"
		}
		judged = append(judged, map[string]any{"n": len(judged) + 1, "about": "x", "why": "y", "relation": rel})
	}
	answer, _ := json.Marshal(map[string]any{"records": judged})
	fakeclaude.Answers(t, string(answer))
	tr := harness.RunTrial(b, draftReview{}, job, func(harness.SessionOptions) []string { return fakeclaude.Argv() })
	if tr.Error != nil {
		t.Fatal(*tr.Error)
	}
	if got := tr.Answer.Records.Keys(); !reflect.DeepEqual(got, []string{"decisions/shopfront/integration/notifications/transactional-email-provider.md"}) {
		t.Errorf("%v", got)
	}
	if *tr.Answer.Outcome != "covered" {
		t.Errorf("outcome %s", *tr.Answer.Outcome)
	}
	if scope, _ := tr.Answer.Meta.Get("scope"); int(scope) != len(judged) {
		t.Errorf("scope %v", scope)
	}
	if *tr.Tok != [3]float64{15, 100, 7} || len(tr.Transcript[0]) != 1 {
		t.Errorf("tok %v, transcript %v", *tr.Tok, tr.Transcript)
	}
}
