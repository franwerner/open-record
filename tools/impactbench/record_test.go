package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/tools/benchhistory"
)

func TestRecordIsRefusedWithDry(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "impact")
	var stdout bytes.Buffer
	err := run([]string{"-store", writeStore(t), "-tasks", writeTasks(t), "-dry", "-record", dir}, &stdout)
	if err == nil || !strings.Contains(err.Error(), "-record") || !strings.Contains(err.Error(), "-dry") {
		t.Fatalf("err = %v, want -record refused with -dry", err)
	}
	if _, statErr := os.Stat(dir); !os.IsNotExist(statErr) {
		t.Errorf("-record with -dry created %s", dir)
	}
}

// A recorded run names the tasks directory it ran, fingerprinted as
// benchhistory fingerprints a query set, says how its params were written,
// and adds one row to the flow folder's README.
func TestRecordWritesTheRunAndOneReadmeRow(t *testing.T) {
	fake := serveFakes(t)
	out := t.TempDir()
	dir := filepath.Join(out, "benchmarks", "impact")
	tasks := writeTasks(t)
	var stdout bytes.Buffer
	err := run([]string{
		"-store", writeStore(t), "-tasks", tasks, "-cache", filepath.Join(out, "cache"), "-limit", "1", "-record", dir,
		"-chat-endpoint", fake.chatURL,
	}, &stdout)
	if err != nil {
		t.Fatal(err)
	}
	records, _ := filepath.Glob(filepath.Join(dir, "*-impactbench.json"))
	if len(records) != 1 {
		t.Fatalf("records = %v, want one", records)
	}
	record, fields, err := benchhistory.Read(records[0])
	if err != nil {
		t.Fatal(err)
	}
	fingerprint, err := benchhistory.Fingerprint(tasks)
	if err != nil {
		t.Fatal(err)
	}
	if record.Tool != "impactbench" || strings.Join(record.Flags, " ") != "-limit 1 -ask guide" {
		t.Errorf("tool = %q, flags = %v", record.Tool, record.Flags)
	}
	if record.Queries.Path != filepath.ToSlash(tasks) || record.Queries.Fingerprint != fingerprint || record.Queries.Count != 1 {
		t.Errorf("queries = %+v, want the tasks directory, fingerprint %s and 1 task", record.Queries, fingerprint)
	}
	if record.Rule != (benchhistory.Rule{SemanticHits: 10, JevThreshold: 0.5, Literal: "guide"}) {
		t.Errorf("rule = %+v", record.Rule)
	}
	if record.Models["embeddings"] == "" || record.Models["jev"] == "" || record.Models["asker"] != defaultAskModel {
		t.Errorf("models = %v", record.Models)
	}
	if record.CostUSD == nil || *record.CostUSD <= 0 {
		t.Errorf("cost_usd = %v, want the sum the fakes reported", record.CostUSD)
	}
	var summary runSummary
	if err := json.Unmarshal(fields["summary"], &summary); err != nil {
		t.Fatal(err)
	}
	if summary.Overall.Tasks != 1 || summary.Overall.ImpactInsideServed != 1 || summary.ByComponent["pay"].Tasks != 1 {
		t.Errorf("summary = %+v", summary)
	}
	if summary.Ask.Mode != askGuide || summary.Ask.Model != defaultAskModel || summary.Ask.Reused || summary.Ask.QuestionsPerTask != 2 {
		t.Errorf("summary ask = %+v", summary.Ask)
	}
	var perQuery []taskRecord
	if err := json.Unmarshal(fields["per_query"], &perQuery); err != nil {
		t.Fatal(err)
	}
	if len(perQuery) != 1 || perQuery[0].ID != "refund-to-card" || perQuery[0].Component != "pay" || perQuery[0].Scope != 3 || perQuery[0].Questions != 2 {
		t.Errorf("per_query = %+v", perQuery)
	}
	if strings.Contains(string(fields["per_query"]), "original card") || strings.Contains(string(fields["per_query"]), "decisions/") ||
		strings.Contains(string(fields["per_query"]), "returned to a customer") {
		t.Error("per_query carries task text, params text or record paths")
	}
	readme, err := os.ReadFile(filepath.Join(dir, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"| impactbench -limit 1 -ask guide | " + record.Version + " | " + fingerprint + " | ",
		"ask guide (" + defaultAskModel + "), 2.0 questions per task: impact served 100% of inside governs",
		"[report](" + filepath.Base(records[0]) + ")",
	} {
		if strings.Count(string(readme), want) != 1 {
			t.Errorf("README should hold %q once:\n%s", want, readme)
		}
	}
}
