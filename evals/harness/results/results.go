// Package results keeps the runs of the eval cases in a local SQLite database, evals/.data/evals.db, ignored
// by git: one row per run, with the recorded run as the runner made it (harness.RunRecord), the numbers the
// UI lists derived from it, and the raw results with every transcript. A run is recorded (compared with the
// next one) or kept only (`--no-record`, or raw results found in evals/.runs/ with no recorded run).
// See evals/README.md#results.
package results

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	_ "modernc.org/sqlite" // the driver: pure Go, no cgo

	"github.com/franwerner/open-record/evals/harness"
)

// Path is the database of this repository: evals/.data/evals.db.
func Path() string { return filepath.Join(harness.Evals(), ".data", "evals.db") }

const schema = `
CREATE TABLE IF NOT EXISTS runs (
  id            INTEGER PRIMARY KEY,
  benchmark     TEXT    NOT NULL,
  date          TEXT    NOT NULL,
  recorded      INTEGER NOT NULL,
  version       TEXT    NOT NULL DEFAULT '',
  commit_sha    TEXT    NOT NULL DEFAULT '',
  dirty         INTEGER NOT NULL DEFAULT 0,
  fingerprint   TEXT    NOT NULL DEFAULT '',
  headline      TEXT    NOT NULL DEFAULT '',
  trials_passed INTEGER,
  trials        INTEGER,
  passk_got     INTEGER,
  passk_of      INTEGER,
  k             INTEGER,
  cost_usd      REAL,
  record        TEXT,
  raw_path      TEXT    NOT NULL DEFAULT '',
  agent_model   TEXT    NOT NULL DEFAULT '',
  agent_effort  TEXT,
  models        TEXT    NOT NULL DEFAULT '[]'
);
CREATE INDEX IF NOT EXISTS runs_by_case ON runs (benchmark, date);
CREATE TABLE IF NOT EXISTS raws (
  run_id INTEGER PRIMARY KEY REFERENCES runs (id) ON DELETE CASCADE,
  body   BLOB NOT NULL
);
CREATE TABLE IF NOT EXISTS judge_reviews (
  run_id    INTEGER NOT NULL REFERENCES runs (id) ON DELETE CASCADE,
  trial     INTEGER NOT NULL,
  key       TEXT    NOT NULL,
  call      INTEGER NOT NULL,
  benchmark TEXT    NOT NULL,
  question  TEXT    NOT NULL,
  judge     TEXT    NOT NULL,
  mark      TEXT    NOT NULL CHECK (mark IN ('agree', 'disagree', 'unsure')),
  note      TEXT    NOT NULL DEFAULT '',
  reviewed  TEXT    NOT NULL,
  PRIMARY KEY (run_id, trial, key, call)
);
`

// migrations bring a database of an older version up to the schema; the index is the version it starts from.
var migrations = []string{
	1: `ALTER TABLE runs ADD COLUMN agent_model TEXT NOT NULL DEFAULT '';
	    ALTER TABLE runs ADD COLUMN agent_effort TEXT;
	    ALTER TABLE runs ADD COLUMN models TEXT NOT NULL DEFAULT '[]';`,
	2: `CREATE TABLE IF NOT EXISTS judge_reviews (
  run_id    INTEGER NOT NULL REFERENCES runs (id) ON DELETE CASCADE,
  trial     INTEGER NOT NULL,
  key       TEXT    NOT NULL,
  call      INTEGER NOT NULL,
  benchmark TEXT    NOT NULL,
  question  TEXT    NOT NULL,
  judge     TEXT    NOT NULL,
  mark      TEXT    NOT NULL CHECK (mark IN ('agree', 'disagree', 'unsure')),
  note      TEXT    NOT NULL DEFAULT '',
  reviewed  TEXT    NOT NULL,
  PRIMARY KEY (run_id, trial, key, call)
);`,
}

const version = 3

// DB is the results database.
type DB struct{ sql *sql.DB }

// Open opens the database at path, creating it and its folder when missing. Several eval processes may
// write it at once: writes wait for each other (busy timeout) and readers never block them (WAL).
func Open(path string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil { //nolint:gosec // G301: a folder of the repository, ignored by git
		return nil, err
	}
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	d := &DB{sql: db}
	if err := d.migrate(); err != nil {
		db.Close() //nolint:errcheck,gosec // already failing; the schema error is the one reported
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return d, nil
}

// migrate creates the schema in a new database, or brings an older one up to it, filling what the new
// columns derive from each run's record and raw results.
func (d *DB) migrate() error {
	var v int
	if err := d.sql.QueryRow(`PRAGMA user_version`).Scan(&v); err != nil {
		return err
	}
	if v == version {
		return nil
	}
	var tables int
	if err := d.sql.QueryRow(`SELECT count(*) FROM sqlite_master WHERE name = 'runs'`).Scan(&tables); err != nil {
		return err
	}
	if tables == 0 {
		v = version
		if _, err := d.sql.Exec(schema); err != nil {
			return err
		}
	}
	for ; v < version; v++ {
		if _, err := d.sql.Exec(migrations[v]); err != nil {
			return err
		}
		if v == 1 {
			if err := d.backfillAgent(); err != nil {
				return err
			}
		}
	}
	_, err := d.sql.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, version))
	return err
}

// backfillAgent fills agent_model, agent_effort and models of every stored run.
func (d *DB) backfillAgent() error {
	rows, err := d.sql.Query(`SELECT r.id, r.record, w.body FROM runs r LEFT JOIN raws w ON w.run_id = r.id`)
	if err != nil {
		return err
	}
	type fill struct {
		id     int64
		run    Run
		models string
	}
	var fills []fill
	for rows.Next() {
		var id int64
		var record sql.NullString
		var raw []byte
		if err := rows.Scan(&id, &record, &raw); err != nil {
			rows.Close() //nolint:errcheck,gosec // already failing
			return err
		}
		var rec *harness.RunRecord
		if record.Valid {
			rec = &harness.RunRecord{}
			if err := json.Unmarshal([]byte(record.String), rec); err != nil {
				rows.Close() //nolint:errcheck,gosec // already failing
				return err
			}
		}
		var r Run
		agentOf(&r, rec, raw)
		m, _ := json.Marshal(r.Models)
		fills = append(fills, fill{id, r, string(m)})
	}
	rows.Close() //nolint:errcheck,gosec // read to the end
	for _, f := range fills {
		if _, err := d.sql.Exec(`UPDATE runs SET agent_model = ?, agent_effort = ?, models = ? WHERE id = ?`,
			f.run.AgentModel, f.run.AgentEffort, f.models, f.id); err != nil {
			return err
		}
	}
	return nil
}

// Close closes the database.
func (d *DB) Close() error { return d.sql.Close() }

// Run is one row of the database: a run of a case, recorded or kept only.
type Run struct {
	ID        int64    `json:"id"`
	Benchmark string   `json:"benchmark"`
	Date      string   `json:"date"`
	Recorded  bool     `json:"recorded"`
	Version   string   `json:"version"`
	Commit    string   `json:"commit"`
	Dirty     bool     `json:"dirty"`
	Headline  string   `json:"headline"`
	Print     string   `json:"fingerprint"`
	Passed    *int     `json:"trials_passed"`
	Trials    *int     `json:"trials"`
	PassKGot  *int     `json:"passk_got"`
	PassKOf   *int     `json:"passk_of"`
	K         *int     `json:"k"`
	CostUSD   *float64 `json:"cost_usd"`
	RawPath   string   `json:"raw_path"`
	// AgentModel is the model the agent's sessions ran with: as the run was told to (its record's agent), or
	// else as the transcripts report it. AgentEffort is the effort it was told, "" for Claude Code's default,
	// nil when the run did not keep it (recorded before 2026-12-18). Models lists every model the transcripts
	// report, subagents' included.
	AgentModel  string   `json:"agent_model"`
	AgentEffort *string  `json:"agent_effort"`
	Models      []string `json:"models"`
	// Record is the recorded run, nil for a run kept only.
	Record *harness.RunRecord `json:"-"`
}

// Add stores a run. record is the recorded run, or nil for one kept only, which then needs date and
// benchmark; raw is its raw results (trials.json), or nil. It returns the run's id.
func (d *DB) Add(benchmark, date string, record *harness.RunRecord, rawPath string, raw []byte) (int64, error) {
	r := Run{Benchmark: benchmark, Date: date, RawPath: rawPath}
	var recordJSON any
	if record != nil {
		derive(&r, *record)
		b, err := json.Marshal(record)
		if err != nil {
			return 0, err
		}
		recordJSON = string(b)
	} else if raw != nil {
		deriveRaw(&r, raw)
	}
	if raw != nil {
		r.CostUSD = costOf(raw)
	}
	agentOf(&r, record, raw)
	models, err := json.Marshal(r.Models)
	if err != nil {
		return 0, err
	}
	tx, err := d.sql.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback() //nolint:errcheck // a no-op once committed
	res, err := tx.Exec(`INSERT INTO runs (benchmark, date, recorded, version, commit_sha, dirty, fingerprint, headline,
		trials_passed, trials, passk_got, passk_of, k, cost_usd, record, raw_path, agent_model, agent_effort, models)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		r.Benchmark, r.Date, record != nil, r.Version, r.Commit, r.Dirty, r.Print, r.Headline,
		r.Passed, r.Trials, r.PassKGot, r.PassKOf, r.K, r.CostUSD, recordJSON, r.RawPath, r.AgentModel, r.AgentEffort, string(models))
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if raw != nil {
		if _, err := tx.Exec(`INSERT INTO raws (run_id, body) VALUES (?, ?)`, id, raw); err != nil {
			return 0, err
		}
	}
	return id, tx.Commit()
}

const columns = `id, benchmark, date, recorded, version, commit_sha, dirty, fingerprint, headline, trials_passed, trials,
	passk_got, passk_of, k, cost_usd, record, raw_path, agent_model, agent_effort, models`

func scan(rows interface{ Scan(...any) error }) (Run, error) {
	var r Run
	var record sql.NullString
	var models string
	err := rows.Scan(&r.ID, &r.Benchmark, &r.Date, &r.Recorded, &r.Version, &r.Commit, &r.Dirty, &r.Print, &r.Headline,
		&r.Passed, &r.Trials, &r.PassKGot, &r.PassKOf, &r.K, &r.CostUSD, &record, &r.RawPath, &r.AgentModel, &r.AgentEffort, &models)
	if err != nil {
		return r, err
	}
	if err := json.Unmarshal([]byte(models), &r.Models); err != nil {
		return r, fmt.Errorf("run %d: models: %w", r.ID, err)
	}
	if record.Valid {
		var rec harness.RunRecord
		if err := json.Unmarshal([]byte(record.String), &rec); err != nil {
			return r, fmt.Errorf("run %d: %w", r.ID, err)
		}
		r.Record = &rec
	}
	return r, nil
}

// Runs lists every run, of one case ("conversational/draft-review") or of all when benchmark is empty,
// oldest first.
func (d *DB) Runs(benchmark string) ([]Run, error) {
	q := `SELECT ` + columns + ` FROM runs`
	var args []any
	if benchmark != "" {
		q += ` WHERE benchmark = ?`
		args = append(args, benchmark)
	}
	rows, err := d.sql.Query(q+` ORDER BY benchmark, date, id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close() //nolint:errcheck // read only
	var out []Run
	for rows.Next() {
		r, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Recorded is Runs narrowed to recorded runs.
func (d *DB) Recorded(benchmark string) ([]Run, error) {
	all, err := d.Runs(benchmark)
	if err != nil {
		return nil, err
	}
	var out []Run
	for _, r := range all {
		if r.Recorded {
			out = append(out, r)
		}
	}
	return out, nil
}

// Get is one run, by id.
func (d *DB) Get(id int64) (Run, error) {
	r, err := scan(d.sql.QueryRow(`SELECT `+columns+` FROM runs WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return r, fmt.Errorf("no run %d", id)
	}
	return r, err
}

// has is whether a run matching the query is stored.
func (d *DB) has(query string, args ...any) (bool, error) {
	var n int
	err := d.sql.QueryRow(`SELECT count(*) FROM runs WHERE `+query, args...).Scan(&n)
	return n > 0, err
}

// derive fills r with what the UI lists of a recorded run: its identity, its trials passed, pass^k, k.
func derive(r *Run, rec harness.RunRecord) {
	r.Benchmark, r.Date, r.Version, r.Commit, r.Dirty = rec.Benchmark, rec.Date, rec.Version, rec.Commit, rec.Dirty
	r.Print, r.Headline = rec.Fingerprint, rec.Summary.Headline
	if r.RawPath == "" {
		r.RawPath = rec.Raw
	}
	rows := rec.Summary.Rows
	var row *harness.Row
	for i := range rows {
		if rows[i].Label == "case" {
			row = &rows[i]
			break
		}
	}
	if row == nil && len(rows) > 0 {
		row = &rows[0]
	}
	if row != nil && row.Cells != nil {
		for _, name := range row.Cells.Keys() {
			c, _ := row.Cells.Get(name)
			switch {
			case name == "pass per trial" && c.Of != nil:
				r.Passed, r.Trials = ptr(c.Got), ptr(*c.Of)
			case strings.HasPrefix(name, "pass^") && c.Of != nil:
				r.PassKGot, r.PassKOf = ptr(c.Got), ptr(*c.Of)
				if k, err := strconv.Atoi(strings.TrimPrefix(name, "pass^")); err == nil {
					r.K = ptr(k)
				}
			}
		}
	}
	// A case over examples counts pass^k per variant, in its headline only: the first one counts.
	if r.PassKGot == nil {
		if m := passKHeadline.FindStringSubmatch(rec.Summary.Headline); m != nil {
			k, _ := strconv.Atoi(m[1])
			got, _ := strconv.Atoi(m[2])
			of, _ := strconv.Atoi(m[3])
			r.K, r.PassKGot, r.PassKOf = ptr(k), ptr(got), ptr(of)
		}
	}
	if r.K == nil && rec.Repeat > 0 {
		r.K = ptr(rec.Repeat)
	}
}

var passKHeadline = regexp.MustCompile(`pass\^(\d+) (\d+) of (\d+)`)

// deriveRaw fills r with what raw results alone say: how many trials passed, when each says.
func deriveRaw(r *Run, raw []byte) {
	var head struct {
		Trials []struct {
			Pass *bool `json:"pass"`
		} `json:"trials"`
	}
	if json.Unmarshal(raw, &head) != nil || len(head.Trials) == 0 {
		return
	}
	passed := 0
	for _, t := range head.Trials {
		if t.Pass == nil {
			return
		}
		if *t.Pass {
			passed++
		}
	}
	r.Passed, r.Trials = ptr(passed), ptr(len(head.Trials))
}

// costOf is the sum of total_cost_usd over the raw results: what Claude Code reports each session it kept
// would cost at API prices. Nil when no session reports one. It is not what a subscription is charged.
func costOf(raw []byte) *float64 {
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return nil
	}
	sum, found := 0.0, false
	var walk func(any)
	walk = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			for k, e := range x {
				if f, ok := e.(float64); ok && k == "total_cost_usd" {
					sum += f
					found = true
					continue
				}
				walk(e)
			}
		case []any:
			for _, e := range x {
				walk(e)
			}
		}
	}
	walk(v)
	if !found {
		return nil
	}
	return &sum
}

// agentOf fills the agent's model and effort of a run: those its record says it was told, or its raw
// results' header (a run kept only), or else the model the transcripts' first session reports, effort
// unknown; and every model the transcripts report.
func agentOf(r *Run, rec *harness.RunRecord, raw []byte) {
	models, first := observedModels(raw)
	r.Models = models
	agent := (*harness.Agent)(nil)
	if rec != nil {
		agent = rec.Agent
	}
	if agent == nil && raw != nil {
		var head struct {
			Agent *harness.Agent `json:"agent"`
		}
		if json.Unmarshal(raw, &head) == nil {
			agent = head.Agent
		}
	}
	if agent != nil {
		r.AgentModel, r.AgentEffort = agent.Model, ptr(agent.Effort)
		return
	}
	r.AgentModel = first
}

// observedModels lists, sorted, every model raw results report — a session's init event, a result's
// modelUsage —, and the model of the first session that started.
func observedModels(raw []byte) (models []string, first string) {
	models = []string{}
	var v any
	if raw == nil || json.Unmarshal(raw, &v) != nil {
		return models, ""
	}
	seen := map[string]bool{}
	var walk func(any)
	walk = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			if m, ok := x["model"].(string); ok && m != "" && x["type"] == "system" && x["subtype"] == "init" {
				if first == "" {
					first = m
				}
				seen[m] = true
			}
			if usage, ok := x["modelUsage"].(map[string]any); ok {
				for m := range usage {
					seen[m] = true
				}
			}
			for _, e := range x {
				walk(e)
			}
		case []any:
			for _, e := range x {
				walk(e)
			}
		}
	}
	walk(v)
	for m := range seen {
		models = append(models, m)
	}
	sort.Strings(models)
	return models, first
}

func ptr[T any](v T) *T { return &v }

// Raw is a run's raw results (trials.json), nil when the run kept none.
func (d *DB) Raw(id int64) ([]byte, error) {
	var b []byte
	err := d.sql.QueryRow(`SELECT body FROM raws WHERE run_id = ?`, id).Scan(&b)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return b, err
}

// Review is the person's mark on one judge call: the call is the n-th of the outcome with key, in the trial
// (its index in the run's raw results) of the run.
type Review struct {
	Run       int64  `json:"run"`
	Trial     int    `json:"trial"`
	Key       string `json:"key"`
	Call      int    `json:"call"`
	Benchmark string `json:"benchmark"`
	Question  string `json:"question"`
	// Judge is the judge's verdict: yes, no or unknown. Mark is the person's: agree, disagree or unsure.
	Judge    string `json:"judge"`
	Mark     string `json:"mark"`
	Note     string `json:"note"`
	Reviewed string `json:"reviewed"`
}

// SetReview stores the person's mark on a judge call, replacing any earlier one.
func (d *DB) SetReview(r Review) error {
	_, err := d.sql.Exec(`INSERT INTO judge_reviews (run_id, trial, key, call, benchmark, question, judge, mark, note, reviewed)
		VALUES (?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT (run_id, trial, key, call) DO UPDATE SET mark = excluded.mark, note = excluded.note, reviewed = excluded.reviewed`,
		r.Run, r.Trial, r.Key, r.Call, r.Benchmark, r.Question, r.Judge, r.Mark, r.Note, r.Reviewed)
	return err
}

// Reviews lists every mark of the person, oldest first.
func (d *DB) Reviews() ([]Review, error) {
	rows, err := d.sql.Query(`SELECT run_id, trial, key, call, benchmark, question, judge, mark, note, reviewed
		FROM judge_reviews ORDER BY reviewed, run_id, trial, key, call`)
	if err != nil {
		return nil, err
	}
	defer rows.Close() //nolint:errcheck // read only
	out := []Review{}
	for rows.Next() {
		var r Review
		if err := rows.Scan(&r.Run, &r.Trial, &r.Key, &r.Call, &r.Benchmark, &r.Question, &r.Judge, &r.Mark, &r.Note, &r.Reviewed); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
