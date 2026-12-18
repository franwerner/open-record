package workflow

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/franwerner/open-record/evals/harness"
)

func mustCheck(t *testing.T, yaml, key string) Check {
	t.Helper()
	raw, err := harness.ParseYAML([]byte(yaml))
	if err != nil {
		t.Fatal(err)
	}
	c, err := ParseCheck(raw, "x", key)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func outcome(key, label, weight string, pass *bool) Outcome {
	step := "end"
	if strings.HasPrefix(key, "update") {
		step = "update"
	}
	return Outcome{Key: key, Step: step, Label: label, Weight: weight, Pass: pass, Why: "w", How: "code"}
}

func fixture(t *testing.T) (ran, said Check, c *Case, trial func(n int, passRan bool, passSaid *bool) Trial) {
	ran = mustCheck(t, "must: {process: {ran: openrecord record edit}}", "update.1")
	said = mustCheck(t, "score: {answer: {mentions: 7 days}}", "update.2")
	c = &Case{Name: "w", Group: "g", Description: "d", Kind: "regression", Trials: 2, Steps: []Step{{ID: "update", Say: "x", Expect: []Check{ran, said}}}, Defaults: true}
	trial = func(n int, passRan bool, passSaid *bool) Trial {
		steps := []StepResult{{ID: "update", Sec: 1, Outcomes: []Outcome{outcome("update.1", ran.Label, "must", yes(passRan)), outcome("update.2", said.Label, "score", passSaid)}}}
		reached := 0
		final := []Outcome{}
		if passRan {
			reached = 1
			for _, d := range Defaults {
				final = append(final, outcome(d.Key, d.Label, "must", yes(true)))
			}
		}
		return Trial{Case: "w", Trial: n, Reached: reached, Steps: steps, Final: final, Pass: passRan, Sec: 10, Tok: [3]float64{100, 0, 5}}
	}
	return ran, said, c, trial
}

func rowOf(s harness.Summary, prefix string) map[string]harness.Cell {
	for _, r := range s.Rows {
		if strings.HasPrefix(r.Label, prefix) {
			out := map[string]harness.Cell{}
			for _, k := range r.Cells.Keys() {
				out[k], _ = r.Cells.Get(k)
			}
			return out
		}
	}
	return nil
}

func TestTheReportCountsEachCheckPerTrial(t *testing.T) {
	_, _, c, trial := fixture(t)
	s, err := Summarize(c, []Trial{trial(1, true, yes(true)), trial(2, false, nil)})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]harness.Cell{"pass per trial": harness.Of(1, 2), "pass@2": harness.Of(1, 1), "pass^2": harness.Of(0, 1), "steps reached": harness.Of(1, 2)}
	if got := rowOf(s, "case"); !reflect.DeepEqual(got, want) {
		t.Errorf("case %v", got)
	}
	for prefix, w := range map[string]map[string]harness.Cell{
		"update.1":      {"passed": harness.Of(1, 2), "unknown": harness.Got(0)},
		"update.2":      {"passed": harness.Of(1, 2), "unknown": harness.Got(1)},
		"default.valid": {"passed": harness.Of(1, 2), "unknown": harness.Got(0)},
	} {
		if got := rowOf(s, prefix); !reflect.DeepEqual(got, w) {
			t.Errorf("%s: %v", prefix, got)
		}
	}
	for _, part := range []string{"not reached in 1", "trial 2, update, process ran=openrecord record edit: failed", "trial 2, update, answer mentions=7 days: unknown"} {
		if !strings.Contains(s.Table, part) {
			t.Errorf("no %q in\n%s", part, s.Table)
		}
	}
}

// noMachine is a machine that must not be reached: process and answer are checked without orlab.
var noMachine = Machine{
	Run:          func(string) Ran { panic("no command") },
	ChangedFiles: func(string) ([]string, error) { panic("no git") },
	NewFiles:     func(string) ([]string, error) { panic("no git") },
	Judge:        func(string, string, string) (Verdict, error) { panic("no judge") },
}

func TestProcessAndAnswerAreCheckedFromTheSessionsEventsAndAnswer(t *testing.T) {
	ran, said, _, _ := fixture(t)
	events := []json.RawMessage{json.RawMessage(`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Bash","input":{"command":"openrecord record edit decisions/a.md --body x"}}]}}`)}
	ctx := Context{Project: "/nowhere", Step: "update", Events: events, Answer: "Sessions now end after 7 days.", JudgeModel: "m"}
	pass := func(c Check, ctx Context) Outcome {
		t.Helper()
		o, err := noMachine.Evaluate(c, ctx)
		if err != nil {
			t.Fatal(err)
		}
		return o
	}
	if o := pass(ran, ctx); o.Pass == nil || !*o.Pass {
		t.Errorf("%+v", o)
	}
	if o := pass(mustCheck(t, "must: {process: {never: sed -i}}", "k"), ctx); o.Pass == nil || !*o.Pass {
		t.Errorf("%+v", o)
	}
	if o := pass(said, ctx); o.Pass == nil || !*o.Pass {
		t.Errorf("%+v", o)
	}
	ctx.Events = nil
	missing := pass(ran, ctx)
	if missing.Pass == nil || *missing.Pass || !strings.Contains(missing.Why, `no command contains "openrecord record edit" (0 commands run)`) {
		t.Errorf("%+v", missing)
	}
}

func TestAFailingValidateIsExplainedByItsErrors(t *testing.T) {
	out := `{"findings":[{"code":"concern-too-flat","severity":"warning","path":"a"},{"code":"body-hash-mismatch","severity":"error","path":"decisions/x.md"}]}`
	if got := ErrorsOf(out); got != "body-hash-mismatch decisions/x.md" {
		t.Errorf("%q", got)
	}
	if got := ErrorsOf("not json"); got != "" {
		t.Errorf("%q", got)
	}
}

func TestAnInvalidTrialCountsNeitherWay(t *testing.T) {
	_, _, c, trial := fixture(t)
	bad := trial(3, false, yes(false))
	bad.Invalid = "step update: the simulated person did not stay within its file (no: invented a price)"
	s, err := Summarize(c, []Trial{trial(1, true, yes(true)), bad})
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Rows[0].Cells.Get("pass per trial"); !reflect.DeepEqual(got, harness.Of(1, 1)) {
		t.Errorf("%v", got)
	}
	for _, part := range []string{"1 invalid", "trial 3: step update: the simulated person did not stay within its file"} {
		if !strings.Contains(s.Table, part) {
			t.Errorf("no %q", part)
		}
	}
}
