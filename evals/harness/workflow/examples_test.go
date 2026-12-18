package workflow

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/franwerner/open-record/evals/harness"
	"github.com/franwerner/open-record/evals/harness/fakeclaude"
	"github.com/franwerner/open-record/evals/harness/flows"
)

func draftReviewCase(t *testing.T) *Case {
	t.Helper()
	w, err := harness.Locate("draft-review", harness.Cases())
	if err != nil {
		t.Fatal(err)
	}
	c, err := Load(w)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// answers33 are the answers task 33 measured (evals/provenance/draft-review/answers-33.json), as the
// trials of a flow case file kept them.
func answers33(t *testing.T) []FlowTrial {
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
	out := make([]FlowTrial, len(answers))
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
		o := flows.DraftOutcome(records)
		out[i] = FlowTrial{
			Variant: x.Variant, Case: x.ID, Trial: x.Run, Sec: &x.Sec, Tok: &x.Tok,
			Answer: &harness.Answer{Records: records, Outcome: &o, Meta: meta},
		}
	}
	return out
}

func trials33(t *testing.T, c *Case) []Trial {
	t.Helper()
	trials, err := FromFlowTrials(c, answers33(t))
	if err != nil {
		t.Fatal(err)
	}
	return trials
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

// evals/cases/conversational/draft-review.yaml, graded by the found aspect and reported per variant, gives
// task 33's table from the answers task 33 measured: the numbers its score.py and same_type.py printed.
func TestDraftReviewGivesTask33sTable(t *testing.T) {
	c := draftReviewCase(t)
	s, err := Summarize(c, trials33(t, c))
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
	if !strings.Contains(s.Table, "| With filter (the chosen folder) | 30 of 34 | 4 of 14 | 12 of 16 | 18 of 18 | 14 of 14 | 1 |") {
		t.Errorf("%s", s.Table)
	}
	check := cells(s, "filter · review.1 · must · found expect={{records}} ignore={{ignore}} outcome={{outcome}}")
	passed, _ := check.Get("passed")
	per, _ := cells(s, "filter").Get("pass per trial")
	if passed.Got != per.Got || *passed.Of != 48 {
		t.Errorf("check %v, pass per trial %v", passed, per)
	}
}

func TestPassAtKCountsAnExamplePassedInAnyTrial(t *testing.T) {
	c := draftReviewCase(t)
	s, err := Summarize(c, trials33(t, c))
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
	c := draftReviewCase(t)
	broken := answers33(t)
	for i := range broken {
		msg := "session ended"
		broken[i].Answer, broken[i].Error = nil, &msg
	}
	trials, err := FromFlowTrials(c, broken)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Summarize(c, trials)
	if err != nil {
		t.Fatal(err)
	}
	if s.Errors != 96 {
		t.Errorf("%d errors", s.Errors)
	}
	for _, r := range s.Rows {
		if c, ok := r.Cells.Get("finds the record"); ok && c.Got != 0 {
			t.Errorf("%s: %v", r.Label, c)
		}
	}
}

// A trial of an example runs the ask step's flow with the variant's options, and grades its answer with
// found.
func TestATrialOfAnExampleAsksTheFlowAndGradesItsAnswer(t *testing.T) {
	c, err := loadYAML(t, examples)
	if err != nil {
		t.Fatal(err)
	}
	all, err := harness.FixtureRecords("shop", "shopfront")
	if err != nil {
		t.Fatal(err)
	}
	var judged []map[string]any
	for _, r := range all {
		if harness.Group(r.Path) != "decisions/shopfront/integration" {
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
	m := noMachine
	m.SessionArgv = func(harness.SessionOptions) []string { return fakeclaude.Argv() }
	tr, err := m.RunTrial(c, World{}, "run", Jobs(c, 1, nil)[0])
	if err != nil {
		t.Fatal(err)
	}
	if tr.Error != "" || !tr.Pass || tr.Example != "e1" || tr.Variant != "filter" || tr.Project != "" || tr.Tok != [3]float64{15, 100, 7} {
		t.Fatalf("%+v", tr)
	}
	s := tr.Steps[0]
	if *s.Reply.Outcome != "covered" || len(s.Transcript) != 1 || len(s.Outcomes) != 1 || !*s.Outcomes[0].Pass {
		t.Errorf("%+v", s)
	}
	if why := s.Outcomes[0].Why; why != "finds 1 of 1; outcome covered" {
		t.Errorf("why %q", why)
	}
}

func TestARecountingVariantRescoresTheAnswersOfTheOneItNames(t *testing.T) {
	c, err := loadYAML(t, examples)
	if err != nil {
		t.Fatal(err)
	}
	records := harness.NewOMap[harness.Relation]()
	records.Set("specs/rule/x.md", harness.Relation{Relation: "covers"})
	o := "covered"
	trial := Trial{Case: c.Name, Example: "e2", Variant: "all", Trial: 1, Steps: []StepResult{{ID: "review", Reply: &harness.Answer{Records: records, Outcome: &o}}}}
	s, err := Summarize(c, []Trial{trial})
	if err != nil {
		t.Fatal(err)
	}
	all, _ := cells(s, "all").Get("pass per trial")
	same, _ := cells(s, "same").Get("pass per trial")
	extra, _ := cells(s, "all").Get("extra")
	if all.String() != "0 of 1" || same.String() != "1 of 1" || extra.Got != 1 {
		t.Errorf("all %v, same %v, extra %v", all, same, extra)
	}
	if !strings.Contains(s.Table, "- e2, all, trial 1, review, found expect={{records}} ignore={{ignore}} outcome={{outcome}}: failed — finds 0 of 0; outcome covered, want new; extra specs/rule/x.md") {
		t.Errorf("%s", s.Table)
	}
}

func TestFlowTrialsNeedACaseWithOneAskStep(t *testing.T) {
	c, err := loadYAML(t, head+"steps:\n  - say: x\n")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := FromFlowTrials(c, nil); err == nil || !strings.Contains(err.Error(), "only a case with examples and one ask step") {
		t.Errorf("%v", err)
	}
	d := draftReviewCase(t)
	if _, err := FromFlowTrials(d, []FlowTrial{{Variant: "all", Case: "c99", Trial: 1}}); err == nil || !strings.Contains(err.Error(), "example c99") {
		t.Errorf("%v", err)
	}
}
