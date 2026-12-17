package harness_test

import (
	"path/filepath"
	"reflect"
	"strings"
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

var gradeBench = &harness.Benchmark{
	Columns:     omap[[]string]("finds the record", []string{"covers", "edit"}, "clashes", []string{"clash"}),
	Outcomes:    []string{"covered", "edit", "new"},
	OutcomeFrom: []string{"covers", "edit"},
}

var gradeCase = &harness.Case{
	ID: "x", Tags: harness.NewOMap[any](), Input: harness.NewOMap[any](),
	Expect: harness.Expect{Outcome: ptr("edit"), Records: omap[[]string]("a.md", []string{"edit"}, "b.md", []string{"clash"}), Ignore: []string{"doubt.md"}},
}

func answer(outcome string, kv ...string) harness.Answer {
	records := harness.NewOMap[harness.Relation]()
	for i := 0; i+1 < len(kv); i += 2 {
		records.Set(kv[i], harness.Relation{Relation: kv[i+1]})
	}
	return harness.Answer{Records: records, Outcome: &outcome}
}

func TestAnAnswerThatFindsEveryRecordPasses(t *testing.T) {
	g := harness.GradeAnswer(answer("edit", "a.md", "edit", "b.md", "clash"), gradeCase, gradeBench)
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
	g := harness.GradeAnswer(answer("edit", "z.md", "edit", "b.md", "clash"), gradeCase, gradeBench)
	if g.Outcome.Right || g.Pass || g.Score != 1.0/3 {
		t.Errorf("%+v", g)
	}
	if !reflect.DeepEqual(g.Missed, []string{"a.md"}) || !reflect.DeepEqual(g.Extra, []string{"z.md"}) {
		t.Errorf("missed %v, extra %v", g.Missed, g.Extra)
	}
}

func TestADoubtfulRecordIsNeitherMissedNorExtra(t *testing.T) {
	g := harness.GradeAnswer(answer("covered", "a.md", "covers", "b.md", "clash", "doubt.md", "edit"), gradeCase, gradeBench)
	if len(g.Extra) != 0 || g.Outcome.Right || g.Score != 2.0/3 {
		t.Errorf("%+v", g)
	}
}

// Every case of every case file is unambiguous enough that its own truth, given as an answer, passes the
// grader: the reference solution an eval task needs.
func TestEveryCasePassesWithItsOwnTruth(t *testing.T) {
	for _, f := range harness.CaseFiles(harness.Cases()) {
		if workflow.IsWorkflow(filepath.Join(harness.Cases(), f)) {
			continue
		}
		name := strings.TrimSuffix(f, ".yaml")
		b, err := harness.Load(name, harness.Cases())
		if err != nil {
			t.Fatal(err)
		}
		for i := range b.Cases {
			c := &b.Cases[i]
			g := harness.GradeAnswer(lint.OwnTruth(c), c, b)
			if !g.Pass || g.Score != 1 {
				t.Errorf("%s %s: %+v", name, c.ID, g)
			}
		}
	}
}
