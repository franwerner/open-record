package harness_test

import (
	"reflect"
	"testing"

	"github.com/franwerner/open-record/evals/harness"
	"github.com/franwerner/open-record/evals/harness/lint"
	"github.com/franwerner/open-record/evals/harness/workflow"
)

func omap[V any](kv ...any) *harness.OMap[V] {
	m := harness.NewOMap[V]()
	for i := 0; i+1 < len(kv); i += 2 {
		m.Set(kv[i].(string), kv[i+1].(V))
	}
	return m
}

func ptr[T any](v T) *T { return &v }

var gradeReport = harness.Report{
	Columns:     omap[[]string]("finds the record", []string{"covers", "edit"}, "clashes", []string{"clash"}),
	Outcomes:    []string{"covered", "edit", "new"},
	OutcomeFrom: []string{"covers", "edit"},
}

var gradeTruth = harness.Expect{Outcome: ptr("edit"), Records: omap[[]string]("a.md", []string{"edit"}, "b.md", []string{"clash"}), Ignore: []string{"doubt.md"}}

func answer(outcome string, kv ...string) harness.Answer {
	records := harness.NewOMap[harness.Relation]()
	for i := 0; i+1 < len(kv); i += 2 {
		records.Set(kv[i], harness.Relation{Relation: kv[i+1]})
	}
	return harness.Answer{Records: records, Outcome: &outcome}
}

func TestAnAnswerThatFindsEveryRecordPasses(t *testing.T) {
	g := harness.GradeAnswer(answer("edit", "a.md", "edit", "b.md", "clash"), gradeTruth, gradeReport)
	if !g.Pass || g.Score != 1 {
		t.Errorf("pass %v, score %v", g.Pass, g.Score)
	}
	f, _ := g.Found.Get("finds the record")
	c, _ := g.Found.Get("clashes")
	if f != (harness.Count{Got: 1, Of: 1}) || c != (harness.Count{Got: 1, Of: 1}) || !reflect.DeepEqual(g.Found.Keys(), []string{"finds the record", "clashes"}) {
		t.Errorf("found %v %v", f, c)
	}
}

func TestTheRightOutcomeOnTheWrongRecordIsNotRight(t *testing.T) {
	g := harness.GradeAnswer(answer("edit", "z.md", "edit", "b.md", "clash"), gradeTruth, gradeReport)
	if g.Outcome.Right || g.Pass || g.Score != 1.0/3 {
		t.Errorf("%+v", g)
	}
	if !reflect.DeepEqual(g.Missed, []string{"a.md"}) || !reflect.DeepEqual(g.Extra, []string{"z.md"}) {
		t.Errorf("missed %v, extra %v", g.Missed, g.Extra)
	}
}

func TestADoubtfulRecordIsNeitherMissedNorExtra(t *testing.T) {
	g := harness.GradeAnswer(answer("covered", "a.md", "covers", "b.md", "clash", "doubt.md", "edit"), gradeTruth, gradeReport)
	if len(g.Extra) != 0 || g.Outcome.Right || g.Score != 2.0/3 {
		t.Errorf("%+v", g)
	}
}

// Every example of every case file is unambiguous enough that its own truth, given as an answer, passes
// each found check: the reference solution an eval task needs.
func TestEveryExamplePassesWithItsOwnTruth(t *testing.T) {
	n := 0
	for _, f := range harness.CaseFiles(harness.Cases()) {
		w, err := harness.Locate(f, harness.Cases())
		if err != nil {
			t.Fatal(err)
		}
		c, err := workflow.Load(w)
		if err != nil {
			t.Fatal(err)
		}
		for i := range c.Examples {
			rc, err := c.For(&c.Examples[i])
			if err != nil {
				t.Fatal(err)
			}
			for _, s := range rc.Steps {
				for _, check := range s.Expect {
					if check.Aspect != "found" {
						continue
					}
					n++
					e := workflow.ExpectOf(check.Props)
					if g := harness.GradeAnswer(lint.OwnTruth(e), e, rc.Report); !g.Pass || g.Score != 1 {
						t.Errorf("%s %s: %+v", f, c.Examples[i].ID, g)
					}
				}
			}
		}
	}
	if n < 24 {
		t.Errorf("%d found checks", n)
	}
}
