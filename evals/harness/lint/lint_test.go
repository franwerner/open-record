package lint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const head = "description: d\nworld: {fixture: shop}\nsteps:\n  - id: s\n    say: hi\n    expect:\n"

func check(t *testing.T, yaml string) []Problem {
	t.Helper()
	root := filepath.Join(t.TempDir(), "cases")
	if err := os.MkdirAll(filepath.Join(root, "conversational"), 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "conversational", "x.yaml")
	if err := os.WriteFile(file, []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	return File(file, root)
}

func TestEveryCaseFilePassesTheLint(t *testing.T) {
	if p := Lint(nil); len(p) != 0 {
		t.Errorf("%v", p)
	}
}

func TestAWrongAspectIsReportedOnItsLine(t *testing.T) {
	p := check(t, head+"      - must: {process: {ran: x}}\n      - must: {proces: {ran: x}}\n")
	if len(p) != 1 || p[0].Line != 8 || !strings.Contains(p[0].Message, "proces is not an aspect") {
		t.Errorf("%v", p)
	}
}

func TestARecordTheFixtureDoesNotHaveIsReported(t *testing.T) {
	p := check(t, head+"      - must: {record: {path: decisions/shopfront/nothing.md, judge: q}}\n")
	if len(p) != 1 || p[0].Line != 7 || !strings.Contains(p[0].Message, "decisions/shopfront/nothing.md is not a record of fixture shop") {
		t.Errorf("%v", p)
	}
}

func TestAFixtureThatDoesNotExistIsReported(t *testing.T) {
	p := check(t, "description: d\nworld: {fixture: nowhere}\nsteps:\n  - say: hi\n")
	if len(p) == 0 || !strings.Contains(p[0].Message, "no fixture nowhere") {
		t.Errorf("%v", p)
	}
}

func TestAFileOutsideTheCasesIsLintedToo(t *testing.T) {
	file := filepath.Join(t.TempDir(), "copy.yaml")
	if err := os.WriteFile(file, []byte(head+"      - must: {proces: {ran: x}}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := Lint([]string{file})
	if len(p) != 1 || p[0].Line != 7 || !strings.Contains(p[0].Message, "proces is not an aspect") {
		t.Errorf("%v", p)
	}
}

func TestATemplateNamingNoKeyIsReportedOnItsLine(t *testing.T) {
	p := check(t, "description: d\nsteps:\n  - ask: draft-review\n    with:\n      store: shop\n      folder: \"{{fodler}}\"\nexamples:\n  - id: e1\n    folder: specs/flow\n")
	if len(p) != 1 || p[0].Line != 6 || p[0].Message != "steps[0].with.folder: {{fodler}} names no key of example e1" {
		t.Errorf("%v", p)
	}
}

func TestAnUnknownStepTypeIsReportedOnItsLine(t *testing.T) {
	p := check(t, "description: d\nworld: {fixture: shop}\nsteps:\n  - say: hi\n  - id: two\n    tell: hi\n")
	if len(p) != 1 || p[0].Line != 5 || !strings.HasPrefix(p[0].Message, "steps[1]: the step type must be one of: say, talk, ask") {
		t.Errorf("%v", p)
	}
}

func TestAPersonAndAFinalCheckArePointedAtTheirLines(t *testing.T) {
	p := check(t, "description: d\nworld: {fixture: shop}\nperson: shop/nobody\nsteps:\n  - say: hi\nexpect:\n  - must: {record: {path: decisions/shopfront/nothing.md, exists: true}}\n")
	if len(p) != 2 || p[0].Line != 3 || p[0].Message != "person: no evals/fixtures/shop/people/nobody.md" ||
		p[1].Line != 7 || p[1].Message != "expect[0]: decisions/shopfront/nothing.md is not a record of fixture shop" {
		t.Errorf("%v", p)
	}
}

func TestAnExampleWhoseTruthNamesNoRecordIsReportedOnItsLine(t *testing.T) {
	p := check(t, "description: d\nsteps:\n  - ask: draft-review\n    with: {store: shop}\n    expect:\n      - must: {found: {expect: \"{{records}}\"}}\nexamples:\n  - id: e1\n    records: {decisions/shopfront/nothing.md: covers}\n")
	if len(p) != 1 || p[0].Line != 8 || p[0].Message != "examples[0] (e1): decisions/shopfront/nothing.md is not a record of fixture shop" {
		t.Errorf("%v", p)
	}
}

func TestAMisspelledNewPropertyIsReportedOnItsLine(t *testing.T) {
	p := check(t, head+"      - must: {process: {output: dependents}}\n      - must: {record: {path: decisions/shopfront/x.md, unchanged_durng_step: true}}\n")
	if len(p) != 1 || p[0].Line != 8 || !strings.Contains(p[0].Message, "record has no property unchanged_durng_step") {
		t.Errorf("%v", p)
	}
}

func TestAFixtureWithNoRecordsHasNoRecordToName(t *testing.T) {
	yaml := "description: d\nworld: {fixture: api-only}\nsteps:\n  - id: s\n    say: hi\n    expect:\n" +
		"      - must: {files: {unchanged: [.openrecord/decisions/]}}\n      - must: {record: {path: decisions/api/x.md, mentions: s3}}\n"
	p := check(t, yaml)
	if len(p) != 1 || p[0].Line != 8 || !strings.Contains(p[0].Message, "decisions/api/x.md is not a record of fixture api-only") {
		t.Errorf("%v", p)
	}
}

func TestAWronglyWrittenStoreOrOrderCheckIsReportedOnItsLine(t *testing.T) {
	p := check(t, head+"      - must: {store: {actors: [registered-user]}}\n      - must: {store: {actor_kinds: [human, robot]}}\n      - must: {process: {before: [a]}}\n")
	if len(p) != 1 || p[0].Line != 8 || !strings.Contains(p[0].Message, "store.actor_kinds must be a list of actor kinds") {
		t.Errorf("%v", p)
	}
	p = check(t, head+"      - must: {process: {befor: [a, b]}}\n")
	if len(p) != 1 || p[0].Line != 7 || !strings.Contains(p[0].Message, "process has no property befor") {
		t.Errorf("%v", p)
	}
}

func TestACodeFileTheFixtureDoesNotHaveIsReportedOnItsLine(t *testing.T) {
	head := "description: d\nworld: {fixture: no-println}\nsteps:\n  - id: s\n    say: hi\n    expect:\n"
	p := check(t, head+"      - must: {code: {path: src/api/handlers/upload.go, checks: pass}}\n      - must: {code: {path: src/api/handlers/uplaod.go, not: fmt.Println}}\n")
	if len(p) != 1 || p[0].Line != 8 || !strings.Contains(p[0].Message, "src/api/handlers/uplaod.go is not a file of fixture no-println") {
		t.Errorf("%v", p)
	}
}

func TestAStoreFileThatIsNotARecordNeedNotExist(t *testing.T) {
	head := "description: d\nworld: {fixture: no-println}\nsteps:\n  - id: s\n    say: hi\n    expect:\n"
	if p := check(t, head+"      - must: {files: {unchanged: [.openrecord/sandbox.json]}}\n      - must: {code: {path: .openrecord/sandbox.json, judge: q}}\n"); len(p) != 0 {
		t.Errorf("%v", p)
	}
}

func TestAMisspelledPropertyOfTheNewAspectsIsReportedOnItsLine(t *testing.T) {
	head := "description: d\nworld: {fixture: no-println}\nsteps:\n  - id: s\n    say: hi\n    expect:\n"
	p := check(t, head+"      - must: {code: {path: src/api/handlers/upload.go, checks: pass}}\n      - must: {store: {checks: {fields: {comand: x}}}}\n")
	if len(p) != 1 || p[0].Line != 8 || !strings.Contains(p[0].Message, "store.checks has no field comand") {
		t.Errorf("%v", p)
	}
}

func TestASetupChangeAndASearchVerdictNameWhatTheFixtureHas(t *testing.T) {
	p := check(t, "description: d\nworld:\n  fixture: wrapped-errors\n  setup:\n    - change: {file: src/api/handlers/nothing.go, replace: a, with: b, commit: true}\n"+
		"steps:\n  - id: s\n    say: hi\n    expect:\n      - must: {search: {verdicts: {decisions/api/structure/nothing.md: governs}}}\n"+
		"      - must: {search: {verdicts: {decisions/api/structure/wrapped-errors.md: governs}}}\n")
	if len(p) != 2 || !strings.Contains(p[0].Message, "world.setup[0].change: src/api/handlers/nothing.go is not a file of fixture wrapped-errors") ||
		!strings.Contains(p[1].Message, "decisions/api/structure/nothing.md is not a record of fixture wrapped-errors") {
		t.Errorf("%v", p)
	}
}

func TestARecordAnAnswerNamesCheckExpectsOrAlsoAcceptsMustExist(t *testing.T) {
	p := check(t, head+"      - must: {answer: {names: {expect: specs/flow/nothing.md, also: [specs/flow/refund-an-order.md, specs/flow/none.md]}}}\n")
	if len(p) != 2 || p[0].Line != 7 || !strings.Contains(p[0].Message, "specs/flow/nothing.md is not a record of fixture shop") ||
		!strings.Contains(p[1].Message, "specs/flow/none.md is not a record of fixture shop") {
		t.Errorf("%v", p)
	}
}
