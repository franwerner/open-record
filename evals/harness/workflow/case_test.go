package workflow

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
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
	refused(t, step("must: {proces: {ran: x}}"), "steps[0].expect[0]: proces is not an aspect: process, files, record, store, code, run, task, gap, compliance, guard, search, answer")
	refused(t, step("must: {process: {rann: x}}"), "process has no property rann: ran, never")
	refused(t, step("should: {process: {ran: x}}"), "a check has one key, must or score, not should")
	refused(t, step("must: {files: {only_changed: a.md}}"), "files.only_changed must be a list of paths")
	refused(t, step("must: {record: {path: a.md}}"), "record needs something to check besides path")
	refused(t, head+"steps:\n  - tlak: x\n", "the step type must be one of: say, talk, ask")
	refused(t, head+"steps:\n  - say: x\nscript: run.sh\n", "unknown key script")
	refused(t, "description: d\nsteps:\n  - say: x\n", "a say step needs world.fixture")
	refused(t, "description: d\nworld: {}\nsteps:\n  - say: x\n", "world.fixture names a fixture")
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

func TestEveryCaseLoads(t *testing.T) {
	n := 0
	for _, f := range harness.CaseFiles(harness.Cases()) {
		w, err := harness.Locate(f, harness.Cases())
		if err != nil {
			t.Fatal(err)
		}
		n++
		if _, err := Load(w); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
	if n < 3 {
		t.Errorf("%d cases", n)
	}
}

const examples = `description: d
steps:
  - id: review
    ask: draft-review
    with: {store: shop, component: shopfront, kind: "{{kind}}", folder: "{{folder}}", draft: "{{draft}}"}
    expect:
      - must: {found: {expect: "{{records}}", ignore: "{{ignore}}", outcome: "{{outcome}}"}}
variants:
  - {name: filter, options: {scope: folder}}
  - {name: all, options: {scope: component}}
  - {name: same, of: all, rescore: same-type}
report: {columns: {finds: [covers, edit]}, outcomes: [covered, edit, new], outcome_from: [covers, edit]}
examples:
  - id: e1
    tags: {kind: decision}
    kind: decision
    folder: decisions/shopfront/integration
    draft: {title: t, description: d, body: b}
    records: {decisions/shopfront/integration/notifications/transactional-email-provider.md: covers}
    ignore: []
    outcome: covered
  - id: e2
    tags: {kind: spec}
    kind: spec
    folder: specs/flow
    draft: {title: t, description: d, body: b}
    records: {}
    ignore: [specs/flow/enter-shipping-address.md]
    outcome: new
`

func TestAnExampleFillsTheTemplatesOfStepsAndChecks(t *testing.T) {
	c, err := loadYAML(t, examples)
	if err != nil {
		t.Fatal(err)
	}
	if c.Fixture != "" || c.Defaults || len(c.Examples) != 2 || len(c.Variants) != 3 {
		t.Fatalf("%+v", c)
	}
	e2, err := c.For(&c.Examples[1])
	if err != nil {
		t.Fatal(err)
	}
	s := e2.Steps[0]
	draft, _ := s.With.Get("draft")
	if s.Ask != "draft-review" || harness.FieldString(s.With, "folder") != "specs/flow" || harness.FieldString(draft, "title") != "t" {
		t.Errorf("%+v", s)
	}
	truth := ExpectOf(s.Expect[0].Props)
	if truth.Records.Len() != 0 || !reflect.DeepEqual(truth.Ignore, []string{"specs/flow/enter-shipping-address.md"}) || *truth.Outcome != "new" {
		t.Errorf("%+v", truth)
	}
	if l := s.Expect[0].Label; l != "found expect={{records}} ignore={{ignore}} outcome={{outcome}}" {
		t.Errorf("label %q", l)
	}
	if k := c.Steps[0].Expect[0].Key; k != "review.1" {
		t.Errorf("key %q", k)
	}
}

func TestATemplateAmongTextIsReplacedByItsText(t *testing.T) {
	ex := &Example{ID: "e", Data: harness.NewOMap[any]()}
	ex.Data.Set("n", 7)
	ex.Data.Set("m", harness.NewOMap[any]())
	if got, err := Resolve("after {{n}} days", ex, "x"); err != nil || got != "after 7 days" {
		t.Errorf("%v %v", got, err)
	}
	if got, err := Resolve("{{ n }}", ex, "x"); err != nil || got != 7 {
		t.Errorf("one template keeps its type: %v %v", got, err)
	}
	if _, err := Resolve("a {{m}}", ex, "x"); err == nil || !strings.Contains(err.Error(), "only a value that is exactly one template can hold one") {
		t.Errorf("%v", err)
	}
}

func TestExamplesVariantsAndFoundAreRefusedWhenWronglyWritten(t *testing.T) {
	refused(t, strings.Replace(examples, `folder: "{{folder}}"`, `folder: "{{fodler}}"`, 1), "steps[0].with.folder: {{fodler}} names no key of example e1")
	refused(t, head+"steps:\n  - say: \"{{x}}\"\n", "steps[0].say: {{x}} names no key: the case has no examples")
	refused(t, strings.Replace(examples, "ask: draft-review", "ask: draft-reviw", 1), "no flow draft-reviw: one of draft-review, impact-review")
	refused(t, strings.Replace(examples, "outcome: new\n", "outcome: maybe\n", 1), "found.outcome maybe is not in report.outcomes (example e2)")
	refused(t, strings.Replace(examples, "rescore: same-type", "rescore: other", 1), "variant same: flow draft-review has no rescore rule other")
	refused(t, strings.Replace(examples, "must: {found:", "must: {answer: {mentions: x}, found:", 1), "must names one aspect")
	refused(t, strings.Replace(examples, "      - must: {found:", "      - must: {process: {ran: x}}\n      - must: {found:", 1), "process checks what an agent did; an ask step's answer is checked with found")
	refused(t, head+"steps:\n  - say: x\n    expect:\n      - must: {found: {expect: {}}}\n", "found checks an ask step's answer")
	refused(t, head+"variants:\n  - {name: a}\nsteps:\n  - say: x\n", "the case has no examples")
	refused(t, strings.Replace(examples, "  - id: e2\n", "  - id: e1\n", 1), "example e1 is declared twice")
	refused(t, examples+"expect:\n  - must: {store: {valid: true}}\n", "final checks look at the trial's project, and the case has no world")
}

func TestJobsListEveryExampleThroughEveryVariantThatRuns(t *testing.T) {
	c, err := loadYAML(t, examples)
	if err != nil {
		t.Fatal(err)
	}
	var got [][3]any
	for _, j := range Jobs(c, 2, nil) {
		got = append(got, [3]any{j.Example.ID, j.Variant.Name, j.Trial})
	}
	want := [][3]any{{"e1", "filter", 1}, {"e1", "filter", 2}, {"e1", "all", 1}, {"e1", "all", 2}, {"e2", "filter", 1}, {"e2", "filter", 2}, {"e2", "all", 1}, {"e2", "all", 2}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%v", got)
	}
	if jobs := Jobs(c, 1, regexp.MustCompile(`^e2 |spec`)); len(jobs) != 2 || jobs[0].Example.ID != "e2" {
		t.Errorf("filter: %+v", jobs)
	}
	plain, err := loadYAML(t, head+"steps:\n  - say: x\n")
	if err != nil {
		t.Fatal(err)
	}
	if jobs := Jobs(plain, 3, nil); len(jobs) != 3 || jobs[2].Trial != 3 || jobs[0].Example != nil {
		t.Errorf("no examples: %+v", jobs)
	}
}

// The agent runs at medium effort unless the case says otherwise; "" leaves it to Claude Code.
func TestTheAgentsEffortIsMediumUnlessTheCaseSays(t *testing.T) {
	for extra, want := range map[string]string{"": "medium", "agent_effort: high\n": "high", "agent_effort: \"\"\n": ""} {
		c, err := loadYAML(t, head+extra+"steps:\n  - say: hi\n")
		if err != nil {
			t.Fatal(err)
		}
		if c.AgentEffort != want || c.AgentModel != DefaultAgentModel {
			t.Errorf("%q: effort %q, want %q", extra, c.AgentEffort, want)
		}
	}
	if _, err := loadYAML(t, head+"agent_effort: huge\nsteps:\n  - say: hi\n"); err == nil || !strings.Contains(err.Error(), "agent_effort must be one of") {
		t.Errorf("an unknown effort: %v", err)
	}
}
