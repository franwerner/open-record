package workflow

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/franwerner/open-record/evals/harness"
)

func loadYAML(t *testing.T, yaml string) (*Case, error) {
	t.Helper()
	dir := t.TempDir()
	file := filepath.Join(dir, "w.yaml")
	if err := os.WriteFile(file, []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	return Load(harness.Where{File: file, Name: "w", Group: "conversational", History: filepath.Join(dir, "h")})
}

const head = "description: d\nworld: {fixture: shop}\n"

func TestAWorkflowCaseIsAWorldStepsAndFinalChecks(t *testing.T) {
	c, err := loadYAML(t, head+`trials: 3
steps:
  - id: update
    say: Change it.
    expect:
      - must: {process: {ran: openrecord record edit}}
      - score: {record: {path: decisions/a/b.md, judge: "Does it say 7?"}}
expect:
  - must: {files: {unchanged: [src/x.go]}}
`)
	if err != nil {
		t.Fatal(err)
	}
	if c.Trials != 3 || c.Kind != "capability" || len(c.Steps) != 1 || c.Steps[0].ID != "update" {
		t.Errorf("%+v", c)
	}
	var got [][3]string
	for _, x := range c.Steps[0].Expect {
		got = append(got, [3]string{x.Key, x.Weight, x.Aspect})
	}
	if !reflect.DeepEqual(got, [][3]string{{"update.1", "must", "process"}, {"update.2", "score", "record"}}) {
		t.Errorf("%v", got)
	}
	if l := c.Steps[0].Expect[1].Label; l != "record path=b.md judge=Does it say 7?" {
		t.Errorf("label %q", l)
	}
	if len(c.Expect) != 1 || c.Expect[0].Key != "end.1" || !c.Defaults {
		t.Errorf("%+v", c.Expect)
	}
}

func refused(t *testing.T, yaml, part string) {
	t.Helper()
	_, err := loadYAML(t, yaml)
	if err == nil || !strings.Contains(err.Error(), part) {
		t.Errorf("error %v, want %q", err, part)
	}
}

func TestAnythingOutsideTheClosedFormatIsRefused(t *testing.T) {
	step := func(check string) string { return head + "steps:\n  - say: x\n    expect:\n      - " + check + "\n" }
	refused(t, step("must: {proces: {ran: x}}"), "steps[0].expect[0]: proces is not an aspect: process, files, record, store, answer")
	refused(t, step("must: {process: {rann: x}}"), "process has no property rann: ran, never")
	refused(t, step("should: {process: {ran: x}}"), "a check has one key, must or score, not should")
	refused(t, step("must: {files: {only_changed: a.md}}"), "files.only_changed must be a list of paths")
	refused(t, step("must: {record: {path: a.md}}"), "record needs something to check besides path")
	refused(t, head+"steps:\n  - tlak: x\n", "the step type must be one of: say")
	refused(t, head+"steps:\n  - say: x\nscript: run.sh\n", "unknown key script")
	refused(t, "description: d\nsteps:\n  - say: x\n", "world.fixture names a fixture")
}

func TestATalkStepNamesHowTheConversationEnds(t *testing.T) {
	c, err := loadYAML(t, head+"person: shop/merchant\nsteps:\n  - id: i\n    talk: Hello\n    until: she is done\n    max_turns: 5\n    expect:\n      - must: {record: {new: true, judge: q}}\n      - score: {conversation: {judge: q}}\n")
	if err != nil {
		t.Fatal(err)
	}
	s := c.Steps[0]
	if s.Type != "talk" || s.Say != "Hello" || s.Until != "she is done" || s.MaxTurns != 5 || c.Person != "shop/merchant" {
		t.Errorf("%+v", s)
	}
	refused(t, head+"steps:\n  - talk: Hello\n    until: done\n", "a talk step needs the case's person")
	refused(t, head+"person: shop/merchant\nsteps:\n  - talk: Hello\n", "talk needs until")
	refused(t, head+"steps:\n  - say: x\n    expect:\n      - must: {record: {new: true, path: a.md, judge: q}}\n", "record names either path or new: true")
}

func TestEveryWorkflowCaseLoads(t *testing.T) {
	n := 0
	for _, f := range harness.CaseFiles(harness.Cases()) {
		w, err := harness.Locate(f, harness.Cases())
		if err != nil {
			t.Fatal(err)
		}
		if !IsWorkflow(w.File) {
			continue
		}
		n++
		if _, err := Load(w); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
	if n < 1 {
		t.Error("no workflow case")
	}
}
