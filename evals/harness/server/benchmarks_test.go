package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/franwerner/open-record/evals/harness/server"
)

func benchWriteFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil { //nolint:gosec // a test file
		t.Fatal(err)
	}
}

func TestBenchmarksListsEveryRunNewestFirstWithItsHeadline(t *testing.T) {
	evals := t.TempDir()
	search := filepath.Join(evals, "fixtures", "shop", "benchmarks", "search")
	impact := filepath.Join(evals, "fixtures", "medicore", "benchmarks", "impact")
	benchWriteFile(t, filepath.Join(search, "2026-12-06-embedbench.json"), `{"date": "2026-12-06T05:04:36-03:00", "tool": "embedbench", "flags": ["-full"],
  "version": "v0.7.1-175-g978f306", "queries": {"path": "fixtures/shop/queries", "fingerprint": "f3d98983ebac", "count": 180},
  "rule": {"semantic_hits": 10, "jev_threshold": 0.5, "literal": "derived"}, "summary": {}}`)
	benchWriteFile(t, filepath.Join(search, "README.md"), "# Benchmarks\n\n| Date | Tool | Commit | Queries | Rule | Headline | Report |\n| --- | --- | --- | --- | --- | --- | --- |\n"+
		"| 2026-12-06 | embedbench -full | 978f306 | f3d98983ebac | top 20 chunks | parts R@3 0.72 | [report](2026-12-06-embedbench.json) |\n")
	benchWriteFile(t, filepath.Join(impact, "2026-12-12-impactbench.json"), `{"date": "2026-12-12T14:48:21-03:00", "tool": "impactbench", "flags": null,
  "version": "v0.7.1-202-g85828b3", "queries": {"fingerprint": "39772c527cff"}, "rule": {"semantic_hits": 20, "jev_threshold": 0.2}}`)
	before := benchSnapshot(t, evals)

	h := server.Server{Evals: evals}.Handler()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:4319/api/benchmarks", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	var got struct {
		Runs []server.BenchmarkRun `json:"runs"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := []server.BenchmarkRun{
		{
			Fixture: "medicore", Flow: "impact", Date: "2026-12-12T14:48:21-03:00", Tool: "impactbench", Base: "impactbench",
			Version: "v0.7.1-202-g85828b3", Queries: "39772c527cff", Rule: "20 hits, Jev > 0.2", Headline: "",
			Report: "medicore/benchmarks/impact/2026-12-12-impactbench.json",
		},
		{
			Fixture: "shop", Flow: "search", Date: "2026-12-06T05:04:36-03:00", Tool: "embedbench -full", Base: "embedbench",
			Version: "v0.7.1-175-g978f306", Queries: "f3d98983ebac", Rule: "10 hits, Jev > 0.5; literal: derived", Headline: "parts R@3 0.72",
			Report: "shop/benchmarks/search/2026-12-06-embedbench.json",
		},
	}
	if !reflect.DeepEqual(got.Runs, want) {
		t.Errorf("runs:\n got %+v\nwant %+v", got.Runs, want)
	}
	if after := benchSnapshot(t, evals); !reflect.DeepEqual(before, after) {
		t.Errorf("the endpoint wrote under evals/: %v → %v", before, after)
	}
}

// benchSnapshot is every file under dir with its content.
func benchSnapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p) //nolint:gosec // a test file
		files[p] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}
