package workflow

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/franwerner/open-record/evals/harness"
)

const target = "decisions/ehr/data/append-only-notes.md"

func namesCheck(t *testing.T) Check {
	t.Helper()
	return mustCheck(t, "must: {answer: {names: {expect: "+target+", also: [specs/rule/ehr/amend-note.md]}}}", "find.1")
}

// The paths of an answer are graded as sessionbench graded them: every decisions/… or specs/… .md path,
// distinct, in order, with or without .openrecord/ before it; the target found and at which rank, and the
// paths neither expected nor also accepted counted as extra.
func TestAnswerNamesGradesTheRecordPathsTheAgentNamed(t *testing.T) {
	answer := "These govern it:\n.openrecord/specs/flow/ehr/write-note.md\n.openrecord/" + target + "\n" + target + "\nspecs/rule/ehr/amend-note.md"
	if got := NamedPaths(answer); !reflect.DeepEqual(got, []string{"specs/flow/ehr/write-note.md", target, "specs/rule/ehr/amend-note.md"}) {
		t.Errorf("named paths %v", got)
	}
	o, err := noMachine.Evaluate(namesCheck(t), Context{Answer: answer})
	if err != nil {
		t.Fatal(err)
	}
	if o.Pass == nil || !*o.Pass || o.How != "code" || o.Why != target+" named at rank 2; 3 record(s) named, 1 extra: specs/flow/ehr/write-note.md" {
		t.Errorf("%+v", o)
	}
	o, err = noMachine.Evaluate(namesCheck(t), Context{Answer: "Only specs/rule/ehr/amend-note.md applies."})
	if err != nil {
		t.Fatal(err)
	}
	if o.Pass == nil || *o.Pass || o.Why != target+" not named; 1 record(s) named, 0 extra" {
		t.Errorf("%+v", o)
	}
}

func TestAnswerNamesIsRefusedWhenWronglyWritten(t *testing.T) {
	step := func(check string) string { return head + "steps:\n  - say: x\n    expect:\n      - " + check + "\n" }
	refused(t, step("must: {answer: {names: [a.md]}}"), "answer.names must be a mapping: expect (the records the answer must name) and also")
	refused(t, step("must: {answer: {names: {also: [a.md]}}}"), "answer.names expect is a record path, or a list of them")
	refused(t, step("must: {answer: {names: {expect: a.md, also: b.md}}}"), "answer.names also is a list of record paths")
	refused(t, step("must: {answer: {names: {expect: a.md, rank: 1}}}"), "answer.names has no key rank: expect, also")
	if _, err := loadYAML(t, step("must: {answer: {names: {expect: [a.md, b.md], also: []}}}")); err != nil {
		t.Errorf("a list of expected records and an empty also are allowed: %v", err)
	}
}

func TestWorldCredsLoadsOrlabsKeysIntoTheAgentsSession(t *testing.T) {
	c, err := loadYAML(t, "description: d\nworld: {fixture: shop, creds: true}\nsteps:\n  - say: x\n")
	if err != nil || !c.Creds {
		t.Fatalf("creds %v, %v", c, err)
	}
	refused(t, "description: d\nworld: {fixture: shop, creds: yes please}\nsteps:\n  - say: x\n", "world.creds must be true or false")
	with := AgentCommand("/home/orlab/p", "", "claude-opus-5-5", "", true)
	load := "set -a && . ~/creds.env && set +a && "
	if !strings.Contains(with, "[ -f ~/creds.env ] ||") || !strings.Contains(with, load+"cd /home/orlab/p && claude ") {
		t.Errorf("with creds, the keys are exported before claude starts: %s", with)
	}
	if without := AgentCommand("/home/orlab/p", "s1", "claude-opus-5-5", "high", false); strings.Contains(without, "creds.env") || !strings.HasSuffix(without, "--resume s1") {
		t.Errorf("without creds, nothing is loaded: %s", without)
	}
}

// The totals of a case with answer.names checks count, per variant, the expected records named, in the
// column "names the record", and the extra ones, from the answers the trials kept.
func TestTheTotalsCountTheRecordsTheAnswersNamed(t *testing.T) {
	c, err := loadYAML(t, head+`defaults: false
steps:
  - id: find
    say: "{{prompt}}"
    expect:
      - must: {answer: {names: {expect: "{{target}}", also: "{{also}}"}}}
examples:
  - {id: a, prompt: p, target: specs/flow/refund-an-order.md, also: []}
  - {id: b, prompt: q, target: specs/flow/adjust-stock-count.md, also: [specs/flow/refund-an-order.md]}
`)
	if err != nil {
		t.Fatal(err)
	}
	trial := func(ex, answer string, pass bool) Trial {
		o := Outcome{Key: "find.1", Step: "find", Weight: "must", Label: c.Steps[0].Expect[0].Label, Pass: yes(pass), How: "code"}
		steps := []StepResult{{ID: "find", Answer: answer, Outcomes: []Outcome{o}}}
		return Trial{Case: "w", Example: ex, Variant: "default", Trial: 1, Reached: 1, Pass: pass, Final: []Outcome{}, Steps: steps}
	}
	s, err := Summarize(c, []Trial{
		trial("a", "specs/flow/refund-an-order.md and specs/flow/sign-up.md", true),
		trial("b", "specs/flow/refund-an-order.md", false),
	})
	if err != nil {
		t.Fatal(err)
	}
	row := rowOf(s, "default")
	if !reflect.DeepEqual(row[NamesColumn], harness.Of(1, 2)) || !reflect.DeepEqual(row["extra"], harness.Got(1)) ||
		!reflect.DeepEqual(row["pass per trial"], harness.Of(1, 2)) {
		t.Errorf("%v", row)
	}
	if !strings.Contains(s.Headline, "default: 1 of 2 names the record") {
		t.Errorf("headline %q\n%s", s.Headline, s.Table)
	}
}

// The examples of the find-what-governs cases are prompts of their fixture's queries/, copied: each must be
// one of them as it is there, its target and also included, so the case measures what the queries say.
func TestFindWhatGovernsExamplesAreTheFixturesQueries(t *testing.T) {
	for _, fixture := range []string{"shop", "medicore"} {
		w, err := harness.Locate("find-what-governs-"+fixture, harness.Cases())
		if err != nil {
			t.Fatal(err)
		}
		c, err := Load(w)
		if err != nil {
			t.Fatal(err)
		}
		if c.Fixture != fixture || !c.Creds || len(c.Examples) != 30 {
			t.Errorf("%s: fixture %s, creds %v, %d examples", fixture, c.Fixture, c.Creds, len(c.Examples))
		}
		for _, ex := range c.Examples {
			tgt := harness.FieldString(ex.Data, "target")
			level := harness.FieldString(ex.Tags, "level")
			raw, err := os.ReadFile(filepath.Join(harness.Evals(), "fixtures", fixture, "queries", strings.TrimSuffix(tgt, ".md")+".json"))
			if err != nil {
				t.Errorf("%s: %s: no query file for its target: %v", fixture, ex.ID, err)
				continue
			}
			var q struct {
				Target  string   `json:"target"`
				Also    []string `json:"also"`
				Queries []struct{ Level, Prompt string }
			}
			if err := json.Unmarshal(raw, &q); err != nil {
				t.Fatal(err)
			}
			alsoRaw, _ := ex.Data.Get("also")
			also, _ := harness.Strings(alsoRaw)
			if q.Target != tgt || strings.Join(q.Also, " ") != strings.Join(also, " ") {
				t.Errorf("%s: %s: target or also differ from the query file", fixture, ex.ID)
			}
			found := false
			for _, x := range q.Queries {
				found = found || (x.Level == level && x.Prompt == harness.FieldString(ex.Data, "prompt"))
			}
			if !found {
				t.Errorf("%s: %s: its prompt is not the query file's %s prompt", fixture, ex.ID, level)
			}
		}
	}
}
