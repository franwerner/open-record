package harness_test

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/franwerner/open-record/evals/harness"
)

func runRecord(date string, found int, fp string) harness.RunRecord {
	cells := harness.NewOMap[harness.Cell]()
	cells.Set("found", harness.Of(found, 34))
	cells.Set("extra", harness.Got(1))
	return harness.RunRecord{
		Date: date, Benchmark: "b", Version: "v1", Commit: "c", Fingerprint: fp, Promptfoo: "0.128.0",
		Repeat: 2, Providers: []string{"x"}, Raw: "r.json",
		Summary: harness.RunSummary{Headline: "found " + harness.JSString(found), Rows: []harness.Row{{Label: "x", Cells: cells}}},
		PerTest: []any{},
	}
}

func TestRecordWritesOneFilePerRun(t *testing.T) {
	dir := t.TempDir()
	a, err := harness.Record(dir, runRecord("2026-12-16T10:00:00.000Z", 30, "abc"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := harness.Record(dir, runRecord("2026-12-16T11:00:00.000Z", 31, "abc"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(a, "2026-12-16.json") || !strings.HasSuffix(b, "2026-12-16-2.json") {
		t.Errorf("%s %s", a, b)
	}
	if r, err := harness.ReadRun(b); err != nil || r.Summary.Headline != "found 31" {
		t.Errorf("read back: %v %+v", err, r.Summary)
	}
	readme, err := os.ReadFile(filepath.Join(dir, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if n := len(regexp.MustCompile(`(?m)^\| \[2026-12-16`).FindAllString(string(readme), -1)); n != 2 {
		t.Errorf("%d rows", n)
	}
	if runs, err := harness.Runs(dir); err != nil || !reflect.DeepEqual(runs, []string{a, b}) {
		t.Errorf("runs %v %v", runs, err)
	}
}

func TestCompareShowsChangedCells(t *testing.T) {
	same := harness.Compare(runRecord("2026-12-16T10:00:00Z", 30, "abc"), runRecord("2026-12-16T11:00:00Z", 32, "abc"))
	if !strings.Contains(same, "| x | 30 of 34 → 32 of 34 | 1 |") || strings.Contains(same, "warning") {
		t.Errorf("%s", same)
	}
	if d := harness.Compare(runRecord("d1", 30, "aaa"), runRecord("d2", 30, "bbb")); !strings.Contains(d, "warning: the fingerprints differ (aaa → bbb)") {
		t.Errorf("%s", d)
	}
}

func TestTheFingerprintChangesWithAnyFileItCovers(t *testing.T) {
	scratch := t.TempDir()
	dir := filepath.Join(scratch, "fp")
	write := func(p, s string) {
		t.Helper()
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, "history"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(dir, "benchmark.yaml"), "a: 1")
	write(filepath.Join(scratch, "flow.go"), "x")
	paths := []string{dir, filepath.Join(scratch, "flow.go")}
	fp := func() string {
		t.Helper()
		s, err := harness.Fingerprint(paths, scratch)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	first := fp()
	write(filepath.Join(dir, "history", "x.json"), "{}")
	write(filepath.Join(dir, "a_test.go"), "")
	if fp() != first {
		t.Error("history or a test changed the fingerprint")
	}
	write(filepath.Join(scratch, "flow.go"), "y")
	if fp() == first {
		t.Error("the flow did not change the fingerprint")
	}
	write(filepath.Join(scratch, "flow.go"), "x")
	write(filepath.Join(dir, "benchmark.yaml"), "a: 2")
	if fp() == first {
		t.Error("the case file did not change the fingerprint")
	}
}

// Rows with other cells — a variant's totals, a check's counts — are compared in tables of their own, so no
// row shows an empty column.
func TestCompareGivesEachKindOfRowItsOwnTable(t *testing.T) {
	run := func(passed int) harness.RunRecord {
		r := runRecord("d", 30, "abc")
		check := harness.NewOMap[harness.Cell]()
		check.Set("passed", harness.Of(passed, 3))
		check.Set("unknown", harness.Got(0))
		r.Summary.Rows = append(r.Summary.Rows, harness.Row{Label: "update.1", Cells: check})
		return r
	}
	got := harness.Compare(run(3), run(2))
	for _, part := range []string{"| | found | extra |\n| --- | --- | --- |\n| x | 30 of 34 | 1 |", "| | passed | unknown |\n| --- | --- | --- |\n| update.1 | 3 of 3 → 2 of 3 | 0 |"} {
		if !strings.Contains(got, part) {
			t.Errorf("no %q in\n%s", part, got)
		}
	}
	if strings.Contains(got, "|  |") {
		t.Errorf("an empty cell in\n%s", got)
	}
}
