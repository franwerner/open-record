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
