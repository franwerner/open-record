package results_test

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite" // to write a database of an older version

	"github.com/franwerner/open-record/evals/harness"
	"github.com/franwerner/open-record/evals/harness/results"
)

func record(date string, passed, trials, passk int) harness.RunRecord {
	cells := harness.NewOMap[harness.Cell]()
	cells.Set("pass per trial", harness.Of(passed, trials))
	cells.Set("pass@2", harness.Of(min(passed, 1), 1))
	cells.Set("pass^2", harness.Of(passk, 1))
	return harness.RunRecord{
		Date: date, Benchmark: "worker/a-case", Version: "v1", Commit: "c", Fingerprint: "fp", Harness: "evals",
		Repeat: 2, Providers: []string{}, Raw: "evals/.runs/worker/a-case/t/trials.json",
		Summary: harness.RunSummary{Headline: "h " + date, Rows: []harness.Row{{Label: "case", Cells: cells}}},
		PerTest: []any{},
	}
}

const raw = `{"started":"2026-12-18T10:00:00Z","kind":"workflow","trials":[
 {"pass":true,"events":[{"type":"result","total_cost_usd":0.5}]},
 {"pass":false,"events":[{"type":"result","total_cost_usd":0.25}]}]}`

func open(t *testing.T) *results.DB {
	t.Helper()
	db, err := results.Open(filepath.Join(t.TempDir(), ".data", "evals.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() }) //nolint:errcheck,gosec // a test database
	return db
}

func TestARecordedRunKeepsItsNumbersAndCost(t *testing.T) {
	db := open(t)
	rec := record("2026-12-18T10:00:00Z", 1, 2, 0)
	id, err := db.Add(rec.Benchmark, rec.Date, &rec, rec.Raw, []byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	r, err := db.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Recorded || *r.Passed != 1 || *r.Trials != 2 || *r.PassKGot != 0 || *r.PassKOf != 1 || *r.K != 2 {
		t.Errorf("%+v", r)
	}
	if r.CostUSD == nil || *r.CostUSD != 0.75 {
		t.Errorf("cost %v", r.CostUSD)
	}
	if r.Record == nil || r.Record.Summary.Headline != rec.Summary.Headline {
		t.Errorf("record %+v", r.Record)
	}
	if got := results.Status(r); got != results.Unstable {
		t.Errorf("status %s", got)
	}
}

func TestAKeptRunIsNotRecorded(t *testing.T) {
	db := open(t)
	if _, err := db.Add("worker/a-case", "2026-12-18T10:00:00Z", nil, "evals/.runs/x/trials.json", []byte(raw)); err != nil {
		t.Fatal(err)
	}
	all, _ := db.Runs("worker/a-case")
	recorded, _ := db.Recorded("worker/a-case")
	if len(all) != 1 || len(recorded) != 0 || *all[0].Passed != 1 || *all[0].Trials != 2 {
		t.Errorf("all %+v recorded %+v", all, recorded)
	}
}

func TestStatusFollowsTheLastRun(t *testing.T) {
	for _, c := range []struct {
		passed, passk int
		want          string
	}{{2, 1, results.Passing}, {1, 0, results.Unstable}, {0, 0, results.Failing}} {
		rec := record("d", c.passed, 2, c.passk)
		db := open(t)
		id, _ := db.Add(rec.Benchmark, rec.Date, &rec, "", nil)
		r, _ := db.Get(id)
		if got := results.Status(r); got != c.want {
			t.Errorf("%d of 2: %s, want %s", c.passed, got, c.want)
		}
	}
}

func TestImportAddsHistoryAndRawsOnce(t *testing.T) {
	repo := t.TempDir()
	write := func(rel, body string) {
		p := filepath.Join(repo, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil { //nolint:gosec // a test file
			t.Fatal(err)
		}
	}
	rec := record("2026-12-18T10:00:00Z", 2, 2, 1)
	b, err := harness.MarshalIndent(rec)
	if err != nil {
		t.Fatal(err)
	}
	write("evals/history/worker/a-case/2026-12-18.json", string(b))
	write("evals/history/worker/a-case/README.md", "# History\n")
	write(rec.Raw, raw)                                   // the recorded run's raw results
	write("evals/.runs/worker/a-case/u/trials.json", raw) // a run kept only
	db := open(t)
	first, err := db.Import(filepath.Join(repo, "evals/history"), filepath.Join(repo, "evals/.runs"), repo)
	if err != nil {
		t.Fatal(err)
	}
	second, err := db.Import(filepath.Join(repo, "evals/history"), filepath.Join(repo, "evals/.runs"), repo)
	if err != nil {
		t.Fatal(err)
	}
	if first != (results.Imported{Recorded: 1, Kept: 1}) || second != (results.Imported{}) {
		t.Errorf("first %+v second %+v", first, second)
	}
	recorded, _ := db.Recorded("worker/a-case")
	if len(recorded) != 1 || recorded[0].CostUSD == nil {
		t.Errorf("%+v", recorded)
	}
}

const rawWithModels = `{"started":"2026-12-18T10:00:00Z","kind":"workflow","trials":[{"pass":true,"events":[[
 {"type":"system","subtype":"init","model":"claude-opus-5-5"},
 {"type":"result","total_cost_usd":0.5,"modelUsage":{"claude-opus-5-5":{},"claude-haiku-5-5":{}}}]]}]}`

func TestTheAgentsModelAndEffortAreKept(t *testing.T) {
	db := open(t)
	rec := record("2026-12-18T10:00:00Z", 2, 2, 1)
	rec.Agent = &harness.Agent{Model: "claude-opus-5-5", Effort: "high"}
	id, err := db.Add(rec.Benchmark, rec.Date, &rec, "", []byte(rawWithModels))
	if err != nil {
		t.Fatal(err)
	}
	r, _ := db.Get(id)
	if r.AgentModel != "claude-opus-5-5" || r.AgentEffort == nil || *r.AgentEffort != "high" {
		t.Errorf("agent %s %v", r.AgentModel, r.AgentEffort)
	}
	if len(r.Models) != 2 || r.Models[0] != "claude-haiku-5-5" || r.Models[1] != "claude-opus-5-5" {
		t.Errorf("models %v", r.Models)
	}
}

func TestARunWithNoAgentKeptTakesTheModelItsTranscriptsReport(t *testing.T) {
	db := open(t)
	rec := record("2026-12-18T10:00:00Z", 2, 2, 1) // recorded before the agent was kept
	id, _ := db.Add(rec.Benchmark, rec.Date, &rec, "", []byte(rawWithModels))
	r, _ := db.Get(id)
	if r.AgentModel != "claude-opus-5-5" || r.AgentEffort != nil {
		t.Errorf("agent %s %v: the effort is unknown", r.AgentModel, r.AgentEffort)
	}
}

func TestADatabaseOfVersionOneIsMigrated(t *testing.T) {
	path := filepath.Join(t.TempDir(), "evals.db")
	old, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`CREATE TABLE runs (id INTEGER PRIMARY KEY, benchmark TEXT NOT NULL, date TEXT NOT NULL, recorded INTEGER NOT NULL,
		 version TEXT NOT NULL DEFAULT '', commit_sha TEXT NOT NULL DEFAULT '', dirty INTEGER NOT NULL DEFAULT 0,
		 fingerprint TEXT NOT NULL DEFAULT '', headline TEXT NOT NULL DEFAULT '', trials_passed INTEGER, trials INTEGER,
		 passk_got INTEGER, passk_of INTEGER, k INTEGER, cost_usd REAL, record TEXT, raw_path TEXT NOT NULL DEFAULT '')`,
		`CREATE TABLE raws (run_id INTEGER PRIMARY KEY, body BLOB NOT NULL)`,
		`INSERT INTO runs (id, benchmark, date, recorded) VALUES (1, 'worker/a-case', 'd', 0)`,
		`PRAGMA user_version = 1`,
	} {
		if _, err := old.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := old.Exec(`INSERT INTO raws (run_id, body) VALUES (1, ?)`, []byte(rawWithModels)); err != nil {
		t.Fatal(err)
	}
	old.Close() //nolint:errcheck,gosec // a test database
	db, err := results.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close() //nolint:errcheck // a test database
	r, err := db.Get(1)
	if err != nil {
		t.Fatal(err)
	}
	if r.AgentModel != "claude-opus-5-5" || len(r.Models) != 2 {
		t.Errorf("%s %v", r.AgentModel, r.Models)
	}
}
