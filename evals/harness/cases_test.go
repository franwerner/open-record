package harness_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/evals/harness"
)

func wantError(t *testing.T, err error, part string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), part) {
		t.Fatalf("error %v, want one containing %q", err, part)
	}
}

func TestACaseIsFoundByItsName(t *testing.T) {
	top := t.TempDir()
	root := filepath.Join(top, "cases")
	for _, dir := range []string{"conversational", "worker"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, dir, "b.yaml"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	_, err := harness.Locate("b", root)
	wantError(t, err, "case b is ambiguous: conversational/b.yaml, worker/b.yaml; name its folder too")
	w, err := harness.Locate("conversational/b", root)
	if err != nil || w.Group != "conversational" || w.Name != "b" || w.History != filepath.Join(top, "history", "conversational", "b") {
		t.Errorf("by folder: %+v %v", w, err)
	}
	if err := os.RemoveAll(filepath.Join(root, "worker")); err != nil {
		t.Fatal(err)
	}
	if w, err := harness.Locate("b", root); err != nil || w.Group != "conversational" {
		t.Errorf("by name: %+v %v", w, err)
	}
	_, err = harness.Locate("nothing", root)
	wantError(t, err, "no case nothing")
}

func TestVariantsRecountOnlyAVariantThatRuns(t *testing.T) {
	load := func(yaml string) ([]harness.Variant, error) {
		raw, err := harness.ParseYAML([]byte(yaml))
		if err != nil {
			t.Fatal(err)
		}
		return harness.LoadVariants(raw, errorf)
	}
	vs, err := load("variants:\n  - {name: a, options: {scope: folder}}\n  - {name: b, of: a, rescore: same-type}\n")
	if err != nil || len(vs) != 2 || !vs[1].HasOf || vs[1].Of != "a" || vs[1].Title != "b" {
		t.Errorf("%+v %v", vs, err)
	}
	if vs, err := load("x: 1\n"); err != nil || len(vs) != 1 || vs[0].Name != "default" {
		t.Errorf("no variants: %+v %v", vs, err)
	}
	_, err = load("variants:\n  - {name: b, of: nothing, rescore: same-type}\n")
	wantError(t, err, "of names no variant that runs")
	_, err = load("variants:\n  - {name: a}\n  - {name: a}\n")
	wantError(t, err, "variant a is declared twice")
}
