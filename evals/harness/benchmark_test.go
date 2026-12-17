package harness_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/franwerner/open-record/evals/harness"
)

const benchBase = `description: d
flow: draft-review
stores: {shop: shopfront}
report: {outcomes: [new, edit]}
`

func casesRoot(t *testing.T) (top, root string, write func(string)) {
	t.Helper()
	top = t.TempDir()
	root = filepath.Join(top, "cases")
	write = func(yaml string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(root, "conversational"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "conversational", "b.yaml"), []byte(yaml), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return top, root, write
}

func wantError(t *testing.T, err error, part string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), part) {
		t.Fatalf("error %v, want one containing %q", err, part)
	}
}

func TestABenchmarkFileIsData(t *testing.T) {
	top, root, write := casesRoot(t)
	write(benchBase + `variants:
  - {name: a, options: {scope: folder}}
  - {name: b, of: a, rescore: same-type}
cases:
  - id: x
    input: {store: shop}
    expect: {outcome: edit, records: {r.md: [covers, edit], s.md: clash}, ignore: [t.md]}
`)
	b, err := harness.Load("b", root)
	if err != nil {
		t.Fatal(err)
	}
	if b.Kind != "capability" || b.Trials != 1 {
		t.Errorf("kind %s, trials %d", b.Kind, b.Trials)
	}
	e := b.Cases[0].Expect
	r, _ := e.Records.Get("r.md")
	s, _ := e.Records.Get("s.md")
	if *e.Outcome != "edit" || !reflect.DeepEqual(e.Records.Keys(), []string{"r.md", "s.md"}) ||
		!reflect.DeepEqual(r, []string{"covers", "edit"}) || !reflect.DeepEqual(s, []string{"clash"}) || !reflect.DeepEqual(e.Ignore, []string{"t.md"}) {
		t.Errorf("expect %+v", e)
	}
	if b.Variants[1].Of != "a" || b.Group != "conversational" || b.History != filepath.Join(top, "history", "conversational", "b") {
		t.Errorf("variant %+v, group %s, history %s", b.Variants[1], b.Group, b.History)
	}
	if c, err := harness.Load("conversational/b", root); err != nil || c.Name != "b" {
		t.Errorf("by folder: %v", err)
	}
}

func TestACaseIsFoundByItsName(t *testing.T) {
	_, root, write := casesRoot(t)
	write(benchBase + "cases:\n  - id: x\n    input: {}\n    expect: {outcome: new}\n")
	if err := os.MkdirAll(filepath.Join(root, "worker"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "worker", "b.yaml"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := harness.Load("b", root)
	wantError(t, err, "case b is ambiguous: conversational/b.yaml, worker/b.yaml; name its folder too")
	if b, err := harness.Load("conversational/b", root); err != nil || b.Group != "conversational" {
		t.Errorf("by folder: %v", err)
	}
	if err := os.RemoveAll(filepath.Join(root, "worker")); err != nil {
		t.Fatal(err)
	}
	_, err = harness.Load("nothing", root)
	wantError(t, err, "no case nothing")
}

func TestAWrongBenchmarkFileIsRefused(t *testing.T) {
	_, root, write := casesRoot(t)
	write(benchBase + "cases:\n  - id: x\n    input: {}\n    expect: {outcome: covered}\n")
	_, err := harness.Load("b", root)
	wantError(t, err, "expect.outcome covered is not in report.outcomes")
	write(benchBase + "cases:\n  - id: x\n    input: {}\n    expect: {outcome: new}\n  - id: x\n    input: {}\n    expect: {outcome: new}\n")
	_, err = harness.Load("b", root)
	wantError(t, err, "case x is declared twice")
	write(benchBase + "variants:\n  - {name: b, of: nothing, rescore: same-type}\ncases:\n  - id: x\n    input: {}\n    expect: {outcome: new}\n")
	_, err = harness.Load("b", root)
	wantError(t, err, "of names no variant that runs")
}
