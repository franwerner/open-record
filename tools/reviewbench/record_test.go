package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/tools/benchhistory"
)

func TestRecordIsRefusedWithDry(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "benchmarks")
	var stdout bytes.Buffer
	err := run([]string{"-store", writeStore(t), "-queries", writeQueries(t), "-dry", "-record", dir}, &stdout)
	if err == nil || !strings.Contains(err.Error(), "-record") || !strings.Contains(err.Error(), "-dry") {
		t.Fatalf("err = %v, want -record refused with -dry", err)
	}
	if _, statErr := os.Stat(dir); !os.IsNotExist(statErr) {
		t.Errorf("-record with -dry created %s", dir)
	}
}

func TestRecordWritesTheReportAndOneReadmeRow(t *testing.T) {
	fake := &fakeOpenRouter{}
	embeddingsServer := httptest.NewServer(fake.embeddings(t))
	defer embeddingsServer.Close()
	jevServer := httptest.NewServer(fake.jev(t))
	defer jevServer.Close()
	chatServer := httptest.NewServer(fake.chat(t))
	defer chatServer.Close()
	t.Setenv("OPENROUTER_API_KEY", "key")
	t.Setenv("OPENRECORD_EMBEDDINGS_ENDPOINT", embeddingsServer.URL)
	t.Setenv("OPENRECORD_JEV_ENDPOINT", jevServer.URL)

	out := t.TempDir()
	dir := filepath.Join(out, "benchmarks")
	queries := writeQueries(t)
	var stdout bytes.Buffer
	err := run([]string{
		"-store", writeStore(t), "-queries", queries, "-cache", filepath.Join(out, "cache"),
		"-chat-endpoint", chatServer.URL, "-literal", "none", "-record", dir,
	}, &stdout)
	if err != nil {
		t.Fatal(err)
	}
	if mds, _ := filepath.Glob(filepath.Join(dir, "*.md")); len(mds) != 1 {
		t.Errorf("files = %v, want only the README beside the record: a recorded run writes no markdown report", mds)
	}
	records, _ := filepath.Glob(filepath.Join(dir, "*-reviewbench.json"))
	if len(records) != 1 {
		t.Fatalf("records = %v, want one", records)
	}
	record, fields := readRecord(t, records[0])
	fingerprint, err := benchhistory.Fingerprint(queries)
	if err != nil {
		t.Fatal(err)
	}
	if record.Tool != "reviewbench" || strings.Join(record.Flags, " ") != "-literal none" {
		t.Errorf("tool = %q, flags = %v", record.Tool, record.Flags)
	}
	if record.Queries.Fingerprint != fingerprint || record.Queries.Count != 2 {
		t.Errorf("queries = %+v, want fingerprint %s and 2 queries", record.Queries, fingerprint)
	}
	if record.Rule != (benchhistory.Rule{SemanticHits: 10, JevThreshold: 0.5, Literal: "none"}) {
		t.Errorf("rule = %+v", record.Rule)
	}
	for _, key := range []string{"embeddings", "jev", "excerpt", "reviewer"} {
		if record.Models[key] == "" {
			t.Errorf("models lack %q: %v", key, record.Models)
		}
	}
	if record.CostUSD == nil || *record.CostUSD <= 0 {
		t.Errorf("cost_usd = %v, want the sum the fakes reported", record.CostUSD)
	}
	var summary struct {
		TargetServed float64                           `json:"target_served"`
		Modes        map[string]modeSummary            `json:"modes"`
		ByLevel      map[string]map[string]modeSummary `json:"by_level"`
	}
	if err := json.Unmarshal(fields["summary"], &summary); err != nil {
		t.Fatal(err)
	}
	if summary.TargetServed != 1 || summary.Modes["full"].Found != 1 || summary.Modes["line"].Found != 0 ||
		summary.ByLevel["full"]["concrete"].Queries != 1 {
		t.Errorf("summary = %+v", summary)
	}
	var perQuery []queryRecord
	if err := json.Unmarshal(fields["per_query"], &perQuery); err != nil {
		t.Fatal(err)
	}
	if len(perQuery) != 2 || !perQuery[0].TargetServed || perQuery[0].Served != 3 ||
		!perQuery[0].Found["llm"] || perQuery[0].Found["line"] || perQuery[0].ReviewerInputTokens["full"] == 0 {
		t.Errorf("per_query = %+v", perQuery)
	}
	if strings.Contains(string(fields["per_query"]), "MARKERXYZ") {
		t.Error("per_query carries record text")
	}
	readme, err := os.ReadFile(filepath.Join(dir, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(readme), "| reviewbench -literal none | "+record.Version+" | ") != 1 {
		t.Fatalf("README should hold one row for the run:\n%s", readme)
	}
	for _, want := range []string{
		"target served 100%; found full 100% (", "line 0% (", "chunk 0% (", "llm 100% (",
		"[report](" + filepath.Base(records[0]) + ")",
	} {
		if !strings.Contains(string(readme), want) {
			t.Errorf("README row lacks %q:\n%s", want, readme)
		}
	}
}

func readRecord(t *testing.T, path string) (benchhistory.Record, map[string]json.RawMessage) {
	t.Helper()
	record, fields, err := benchhistory.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	return record, fields
}
