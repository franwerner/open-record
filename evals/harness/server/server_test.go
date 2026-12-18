package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/franwerner/open-record/evals/harness"
	"github.com/franwerner/open-record/evals/harness/results"
	"github.com/franwerner/open-record/evals/harness/server"
)

func setup(t *testing.T) http.Handler {
	t.Helper()
	return setupWith(t, nil)
}

func setupWith(t *testing.T, jobs *server.Jobs) http.Handler {
	t.Helper()
	dir := t.TempDir()
	cases := filepath.Join(dir, "cases")
	for _, f := range []string{"worker/ran.yaml", "worker/never-ran.yaml"} {
		p := filepath.Join(cases, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("description: d\nkind: regression\nworld: {fixture: shop}\nsteps:\n  - say: hi\n"), 0o644); err != nil { //nolint:gosec // a test file
			t.Fatal(err)
		}
	}
	db, err := results.Open(filepath.Join(dir, "evals.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() }) //nolint:errcheck,gosec // a test database
	cells := harness.NewOMap[harness.Cell]()
	cells.Set("pass per trial", harness.Of(0, 2))
	rec := harness.RunRecord{Date: "2026-12-18T10:00:00Z", Benchmark: "worker/ran", Summary: harness.RunSummary{Rows: []harness.Row{{Label: "case", Cells: cells}}}}
	if _, err := db.Add(rec.Benchmark, rec.Date, &rec, "", nil); err != nil {
		t.Fatal(err)
	}
	return server.Server{DB: db, Cases: cases, UI: filepath.Join(dir, "dist"), Jobs: jobs}.Handler()
}

func TestCasesListsEveryCaseWithItsLastRun(t *testing.T) {
	h := setup(t)
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:4319/api/cases", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	var body struct {
		Cases []server.CaseRow `json:"cases"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	got := map[string]server.CaseRow{}
	for _, c := range body.Cases {
		got[c.Role+"/"+c.Name] = c
	}
	if c := got["worker/ran"]; c.Status != results.Failing || c.Runs != 1 || len(c.Trend) != 1 || *c.Trend[0].Rate != 0 {
		t.Errorf("ran: %+v", c)
	}
	if c := got["worker/never-ran"]; c.Status != results.Never || c.Runs != 0 || c.Last != nil {
		t.Errorf("never-ran: %+v", c)
	}
}

func TestARequestForAnotherHostIsRefused(t *testing.T) {
	h := setup(t)
	for host, want := range map[string]int{"127.0.0.1:4319": http.StatusOK, "localhost:4319": http.StatusOK, "evil.example:4319": http.StatusForbidden} {
		req := httptest.NewRequest(http.MethodGet, "http://"+host+"/api/cases", nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != want {
			t.Errorf("%s: %d, want %d", host, w.Code, want)
		}
	}
}

func get(t *testing.T, h http.Handler, path string) (int, map[string]any) {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:4319"+path, nil))
	var body map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	return w.Code, body
}

func TestTheCaseAndRunRoutesAnswer(t *testing.T) {
	h := setup(t)
	if code, body := get(t, h, "/api/cases/worker/ran"); code != http.StatusOK || len(body["runs"].([]any)) != 1 {
		t.Errorf("case: %d %v", code, body)
	}
	if code, body := get(t, h, "/api/runs/1"); code != http.StatusOK || body["grid"] != nil || body["problem"] == "" {
		t.Errorf("a run with no raw results: %d %v", code, body)
	}
	for path, want := range map[string]int{
		"/api/runs/1/trials/0":   http.StatusNotFound,
		"/api/runs/99":           http.StatusNotFound,
		"/api/runs/1/compare/99": http.StatusNotFound,
		"/api/nothing":           http.StatusNotFound,
	} {
		if code, _ := get(t, h, path); code != want {
			t.Errorf("%s: %d, want %d", path, code, want)
		}
	}
}

func TestAHostGivenWithAllowHostIsAccepted(t *testing.T) {
	h := server.Server{AllowHosts: []string{"box.tail1.ts.net."}}.Handler()
	for host, want := range map[string]int{"box.tail1.ts.net": http.StatusNotFound, "box.tail1.ts.net:443": http.StatusNotFound, "other.ts.net": http.StatusForbidden} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "http://"+host+"/api/nothing", nil))
		if w.Code != want {
			t.Errorf("%s: %d, want %d", host, w.Code, want)
		}
	}
}
