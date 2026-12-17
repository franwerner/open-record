package benchhistory

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// The same queries must keep the same fingerprint, or recorded runs stop
// comparing. shop's changed once, on purpose: its runs up to 2026-12-07 carry
// 7714ee8c5162, from before the fixture was rearranged by real boundaries.
func TestQueriesFingerprintReproducesTheRecordedOnes(t *testing.T) {
	for path, want := range map[string]string{
		filepath.Join("..", "..", "evals", "fixtures", "shop", "queries"): "2a1f2c81f859",
		filepath.Join("..", "embedbench", "queries.json"):                 "3059dbccd5cb",
	} {
		got, err := Fingerprint(path)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("Fingerprint(%s) = %s, want %s", path, got, want)
		}
	}
}

func readRecord(t *testing.T, path string) (Record, map[string]json.RawMessage) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var record Record
	if err := json.Unmarshal(raw, &record); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}
	return record, fields
}

func TestRecordRunWritesJSONAndNeverOverwrites(t *testing.T) {
	now = func() time.Time { return time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { now = time.Now })
	dir := filepath.Join(t.TempDir(), "benchmarks")
	cost := 0.25
	first, err := Write(dir, Record{
		Tool: "reviewbench", Flags: []string{"-literal", "none"},
		Queries: Queries{Path: filepath.Join("..", "embedbench", "queries.json"), Count: 3},
		Rule:    ServingRule("none"), Models: map[string]string{"reviewer": "m"}, CostUSD: &cost,
		Summary: map[string]any{"target_served": 0.99}, PerQuery: []map[string]any{{"id": "q1"}},
	}, "target served 99%")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(first) != "2026-12-06-reviewbench.json" {
		t.Errorf("first record = %s, want 2026-12-06-reviewbench.json", first)
	}
	record, fields := readRecord(t, first)
	if _, err := time.Parse(time.RFC3339, record.Date); err != nil {
		t.Errorf("date %q is not RFC 3339: %v", record.Date, err)
	}
	if record.Version == "" || !regexp.MustCompile(`^[0-9a-f]{40}$`).MatchString(record.Commit) {
		t.Errorf("version = %q, commit = %q, want git describe and a full SHA", record.Version, record.Commit)
	}
	if record.Dirty != strings.HasSuffix(record.Version, "-dirty") {
		t.Errorf("dirty = %v disagrees with version %q", record.Dirty, record.Version)
	}
	if record.Queries.Fingerprint != "3059dbccd5cb" || record.Queries.Count != 3 || record.Queries.Path != "../embedbench/queries.json" {
		t.Errorf("queries = %+v", record.Queries)
	}
	if record.Rule != (Rule{SemanticHits: 10, JevThreshold: 0.5, Literal: "none"}) {
		t.Errorf("rule = %+v", record.Rule)
	}
	if record.CostUSD == nil || *record.CostUSD != 0.25 || record.Models["reviewer"] != "m" {
		t.Errorf("cost = %v, models = %v", record.CostUSD, record.Models)
	}
	for _, key := range []string{"summary", "per_query", "flags", "tool"} {
		if _, ok := fields[key]; !ok {
			t.Errorf("record lacks %q", key)
		}
	}
	before, _ := os.ReadFile(first)

	second, err := Write(dir, Record{
		Tool:    "reviewbench",
		Queries: Queries{Path: filepath.Join("..", "embedbench", "queries.json"), Count: 3},
		Rule:    ServingRule("derived"),
	}, "second")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(second) != "2026-12-06-reviewbench-2.json" {
		t.Errorf("second record = %s, want 2026-12-06-reviewbench-2.json", second)
	}
	if after, _ := os.ReadFile(first); string(after) != string(before) {
		t.Error("the second run overwrote the first record")
	}
	if _, fields := readRecord(t, second); string(fields["cost_usd"]) != "null" {
		t.Errorf("cost_usd = %s, want null when no response reported a cost", fields["cost_usd"])
	}

	readme, err := os.ReadFile(filepath.Join(dir, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(readme)
	if !strings.HasPrefix(text, "# Benchmarks\n\nOne row per recorded run, newest last.") {
		t.Errorf("README does not open with the header and the rules:\n%s", text)
	}
	if strings.Count(text, "| Date | Tool | Version | Queries | Rule | Headline | Report |") != 1 {
		t.Errorf("README should hold one table header:\n%s", text)
	}
	if rows := strings.Count(text, "\n| 2026-12-06 |"); rows != 2 {
		t.Errorf("README holds %d rows after two runs, want 2:\n%s", rows, text)
	}
	for _, want := range []string{
		"| 2026-12-06 | reviewbench -literal none | " + record.Version + " | 3059dbccd5cb | 10 hits, Jev > 0.5; literal: none | target served 99% | [report](2026-12-06-reviewbench.json) |\n",
		" | 3059dbccd5cb | 10 hits, Jev > 0.5; literal: derived | second | [report](2026-12-06-reviewbench-2.json) |\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("README lacks %q:\n%s", want, text)
		}
	}
}

func TestRecordRunAppendsToAnExistingReadme(t *testing.T) {
	dir := t.TempDir()
	existing := "# Shop\n\n| Date | Tool | Commit | Queries | Rule | Headline | Report |\n| --- | --- | --- | --- | --- | --- | --- |\n| old | row |"
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte(existing), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Write(dir, Record{
		Tool:    "reviewbench",
		Queries: Queries{Path: filepath.Join("..", "embedbench", "queries.json"), Count: 1}, Rule: ServingRule(""),
	}, "h"); err != nil {
		t.Fatal(err)
	}
	readme, _ := os.ReadFile(filepath.Join(dir, "README.md"))
	text := string(readme)
	if !strings.HasPrefix(text, existing+"\n| ") || strings.Count(text, "\n| ") != 4 {
		t.Errorf("README should keep its content and its header and gain one row:\n%s", text)
	}
}

// Every run recorded in a fixture loads, and carries what makes runs
// comparable: a version, a commit, a query-set fingerprint and a rule.
func TestEveryRecordedRunLoads(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("..", "..", "evals", "fixtures", "*", "benchmarks", "*", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("no recorded run found under evals/fixtures/*/benchmarks/*")
	}
	for _, path := range paths {
		record, _, err := Read(path)
		if err != nil {
			t.Errorf("%v", err)
			continue
		}
		if record.Version == "" || record.Commit == "" || record.Queries.Fingerprint == "" || record.Rule.SemanticHits == 0 {
			t.Errorf("%s lacks a version, commit, fingerprint or rule: %+v", path, record)
		}
	}
}
