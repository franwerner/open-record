package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/evals/tools/benchhistory"
)

func TestRecordIsRefusedWithDry(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "benchmarks")
	var stdout bytes.Buffer
	err := run([]string{"-store", fixtureStore(t), "-dry", "-record", dir}, &stdout)
	if err == nil || !strings.Contains(err.Error(), "-record") || !strings.Contains(err.Error(), "-dry") {
		t.Fatalf("err = %v, want -record refused with -dry", err)
	}
	if _, statErr := os.Stat(dir); !os.IsNotExist(statErr) {
		t.Errorf("-record with -dry created %s", dir)
	}
}

// fakeEmbeddings answers every input with a vector of its length and reports
// a cost per request, as OpenRouter does.
func fakeEmbeddings(t *testing.T, requests *int) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*requests++
		var body struct {
			Input []string `json:"input"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			return
		}
		type item struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		}
		data := make([]item, len(body.Input))
		for index, input := range body.Input {
			data[index] = item{Index: index, Embedding: []float32{float32(len(input)), 1}}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data, "usage": map[string]any{"cost": 0.5}}) //nolint:errcheck // test server
	}))
}

func TestRecordWritesTheReportAndOneReadmeRow(t *testing.T) {
	requests := 0
	server := fakeEmbeddings(t, &requests)
	defer server.Close()
	t.Setenv("OPENROUTER_API_KEY", "key")
	out := t.TempDir()
	dir := filepath.Join(out, "benchmarks")
	var stdout bytes.Buffer
	err := run([]string{
		"-store", fixtureStore(t), "-endpoint", server.URL, "-cache", filepath.Join(out, "cache"),
		"-queries", "queries.json", "-variants", "parts", "-record", dir,
	}, &stdout)
	if err != nil {
		t.Fatal(err)
	}
	if mds, _ := filepath.Glob(filepath.Join(dir, "*.md")); len(mds) != 1 {
		t.Errorf("files = %v, want only the README beside the record", mds)
	}
	records, _ := filepath.Glob(filepath.Join(dir, "*-embedbench.json"))
	if len(records) != 1 {
		t.Fatalf("records = %v, want one", records)
	}
	record, fields := readRecord(t, records[0])
	queries, err := loadQueries("queries.json")
	if err != nil {
		t.Fatal(err)
	}
	if record.Tool != "embedbench" || strings.Join(record.Flags, " ") != "-variants parts" {
		t.Errorf("tool = %q, flags = %v", record.Tool, record.Flags)
	}
	if record.Queries.Fingerprint != "3059dbccd5cb" || record.Queries.Count != len(queries) || record.Queries.Path != "queries.json" {
		t.Errorf("queries = %+v", record.Queries)
	}
	if record.Rule != (benchhistory.Rule{SemanticHits: 10, JevThreshold: 0.5, Literal: "given"}) {
		t.Errorf("rule = %+v", record.Rule)
	}
	if record.Models["embeddings"] != "openai/text-embedding-3-small" {
		t.Errorf("models = %v", record.Models)
	}
	if record.CostUSD == nil || *record.CostUSD != 0.5*float64(requests) {
		t.Errorf("cost_usd = %v, want %v", record.CostUSD, 0.5*float64(requests))
	}
	var summary struct {
		Variants map[string]variantSummary `json:"variants"`
	}
	if err := json.Unmarshal(fields["summary"], &summary); err != nil {
		t.Fatal(err)
	}
	if _, ok := summary.Variants["parts"]; !ok || len(summary.Variants) != 1 {
		t.Errorf("summary = %s", fields["summary"])
	}
	var perQuery []queryRecord
	if err := json.Unmarshal(fields["per_query"], &perQuery); err != nil {
		t.Fatal(err)
	}
	if len(perQuery) != len(queries) || perQuery[0].ID != queries[0].ID || len(perQuery[0].Ranks["parts"]) != len(queries[0].Relevant) {
		t.Errorf("per_query[0] = %+v", perQuery[0])
	}
	readme, err := os.ReadFile(filepath.Join(dir, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(readme), "| embedbench -variants parts | "+record.Version+" | ") != 1 {
		t.Fatalf("README should hold one row for the run:\n%s", readme)
	}
	for _, want := range []string{"| parts R@3 ", " MRR ", "[report](" + filepath.Base(records[0]) + ")"} {
		if !strings.Contains(string(readme), want) {
			t.Errorf("README row lacks %q:\n%s", want, readme)
		}
	}
}

func TestEmbedHeadlineAddsServedPerQueryWithFull(t *testing.T) {
	chosen := []variant{{Name: "whole"}, {Name: "parts"}}
	results := map[string][]result{
		"whole": {{Recall3: 1, RR: 1}, {Recall3: 0, RR: 0.5}},
		"parts": {{Recall3: 1, RR: 1}, {Recall3: 1, RR: 1}},
	}
	if got, want := embedHeadline(chosen, results, nil), "whole R@3 0.50 MRR 0.75; parts R@3 1.00 MRR 1.00"; got != want {
		t.Errorf("headline = %q, want %q", got, want)
	}
	servedResults := []served{{Total: 10}, {Total: 13}}
	if got, want := embedHeadline(chosen, results, servedResults), "whole R@3 0.50 MRR 0.75; parts R@3 1.00 MRR 1.00; 11.5 served per query"; got != want {
		t.Errorf("headline with -full = %q, want %q", got, want)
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
