package harness

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// StartRunTasks opens a run over scope and sets its tasks, returning the
// run's id and worktree.
func StartRunTasks(t *testing.T, repo string, scope []string, tasks []map[string]any) (string, string) {
	t.Helper()
	args := append([]string{"run", "start", "--scope"}, scope...)
	start := Decode[RunStartOutput](t, MustRun(t, repo, args...))
	MustRun(t, repo, "run", "tasks", "set", start.Run.ID, "--tasks", TaskListJSON(t, tasks))
	return start.Run.ID, start.Run.Worktree
}

func Task(id string, records ...string) map[string]any {
	return map[string]any{"id": id, "title": id, "records": records, "depends_on": []string{}}
}

// FinishTask starts and closes one task, writing the given files into the
// worktree in between, so the task changed exactly those.
func FinishTask(t *testing.T, repo, worktree, id, taskID string, files map[string]string, extra ...string) {
	t.Helper()
	MustRun(t, repo, "run", "task", "start", id, taskID)
	for name, content := range files {
		full := filepath.Join(worktree, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	MustRun(t, repo, append([]string{"run", "task", "done", id, taskID}, extra...)...)
}

// MergeRun commits a run's worktree, closes the run, and merges its branch
// into the main checkout — how a run's compliance reaches the main branch.
func MergeRun(t *testing.T, repo, worktree, id string) {
	t.Helper()
	GitCommitAll(t, worktree, "run "+id)
	MustRun(t, repo, "run", "close", id)
	GitIn(t, repo, "-c", "user.name=test", "-c", "user.email=test@example.com", "merge", "-q", "--no-edit", "run/"+id)
}

// AdoptViaRun gets records a fulfilled compliance event the only way there
// is (task 22): a run whose one task covers them, closed as audited with no
// code change, merged back into the main checkout. The first time a record
// goes through it, the event is adopted; every later time, verified.
func AdoptViaRun(t *testing.T, repo string, records ...string) {
	t.Helper()
	CommitIfDirty(t, repo)
	id, wt := StartRunTasks(t, repo, records, []map[string]any{Task("verify", records...)})
	FinishTask(t, repo, wt, id, "verify", nil, "--audited")
	MergeRun(t, repo, wt, id)
}

// BlockViaRun gets record a blocked compliance event through a run whose
// task a gap blocks, then merges that run back into the main checkout.
func BlockViaRun(t *testing.T, repo, record string, gapArgs ...string) {
	t.Helper()
	CommitIfDirty(t, repo)
	id, wt := StartRunTasks(t, repo, []string{record}, []map[string]any{Task("blocked", record)})
	args := append([]string{
		"run", "gap", "add", id, "--id", "g1", "--question", "What is missing?",
		"--evidence", record, "--blocks", "blocked",
	}, gapArgs...)
	MustRun(t, repo, args...)
	MergeRun(t, repo, wt, id)
}

type (
	PlanCheckRefJSON struct {
		ID      string `json:"id"`
		Command string `json:"command"`
		Needs   string `json:"needs,omitempty"`
	}
	PlanRecordJSON struct {
		Path          string              `json:"path"`
		Status        string              `json:"status"`
		Description   string              `json:"description"`
		BodyHash      string              `json:"body_hash"`
		Compliance    string              `json:"compliance"`
		PossiblyStale bool                `json:"possibly_stale"`
		VerifiedBy    []PlanCheckRefJSON  `json:"verified_by"`
		Scenarios     map[string][]string `json:"scenarios,omitempty"`
	}
	OutsideScopeRecordJSON struct {
		Path        string   `json:"path"`
		Status      string   `json:"status"`
		Description string   `json:"description"`
		Compliance  string   `json:"compliance"`
		NeededBy    []string `json:"needed_by"`
	}
	PlanJSON struct {
		Records      []PlanRecordJSON         `json:"records"`
		OutsideScope []OutsideScopeRecordJSON `json:"outside_scope"`
		Hash         string                   `json:"hash"`
	}
	RunJSON struct {
		ID     string   `json:"id"`
		Scope  []string `json:"scope"`
		Reason string   `json:"reason"`
		// Worktree and Branch are the run's own git worktree (issue 20).
		Worktree string `json:"worktree"`
		Branch   string `json:"branch"`
		Commit   string `json:"commit"`
		State    string `json:"state"`
		Created  string `json:"created"`
		Hash     string `json:"hash"`
	}
	RunStartOutput struct {
		Run  RunJSON  `json:"run"`
		Plan PlanJSON `json:"plan"`
	}
	TaskExecutionFilesJSON struct {
		Modified []string `json:"modified"`
		Created  []string `json:"created"`
		Deleted  []string `json:"deleted"`
	}
	// TaskViewJSON is `run task start`/`run task done`'s own "task" field:
	// the definition merged with the execution state (and, once done,
	// its files) — never persisted as such anywhere; see
	// internal/cli/execution_tasks.go's own taskView.
	TaskViewJSON struct {
		ID        string                  `json:"id"`
		Title     string                  `json:"title"`
		Records   []string                `json:"records"`
		DependsOn []string                `json:"depends_on"`
		State     string                  `json:"state"`
		Files     *TaskExecutionFilesJSON `json:"files,omitempty"`
	}
	TaskActionOutput struct {
		Run  string       `json:"run"`
		Task TaskViewJSON `json:"task"`
	}
)

// ExecFixture builds, from scratch with `openrecord` commands only, a
// small git repository: one component (`api`), a concern with two
// decisions (`decision-a`, no links; `decision-b`, depending on
// `decision-a`) and a flow spec (`upload`) naming `api`. Every test below
// adds whatever else its own case needs.
func ExecFixture(t *testing.T) string {
	t.Helper()
	repo := Bare(t)
	if err := os.MkdirAll(filepath.Join(repo, "src", "api", "handlers"), 0o755); err != nil {
		t.Fatal(err)
	}

	MustRun(t, repo, "component", "add", "api", "--path", "src/api",
		"--title", "API", "--description", "The HTTP surface.")
	MustRun(t, repo, "level", "add", "decisions/api/structure")
	MustRun(t, repo, "level", "add", "specs/rule")

	decisionBody := ImpactDecisionBody()
	MustRun(t, repo, "record", "write", "decisions/api/structure/decision-a.md",
		"--title", "Decision A", "--description", "A structural decision.",
		"--status", "accepted", "--body-file", AnchorsBody(t, "exec-a.md", decisionBody))
	MustRun(t, repo, "record", "write", "decisions/api/structure/decision-b.md",
		"--title", "Decision B", "--description", "Depends on decision A.",
		"--status", "accepted", "--body-file", AnchorsBody(t, "exec-b.md", decisionBody))

	MustRun(t, repo, "record", "write", "specs/rule/upload.md",
		"--title", "Upload a file", "--description", "A user uploads a file.",
		"--status", "accepted", "--components", "api", "--body-file", AnchorsBody(t, "exec-upload.md", ComplianceSpecBody()))

	GitCommit(t, repo)
	return repo
}

// TaskListJSON encodes tasks as the JSON `run tasks set` reads.
func TaskListJSON(t *testing.T, tasks []map[string]any) string {
	t.Helper()
	raw, err := json.Marshal(tasks)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// WriteFile writes content to a temp file and returns its path.
func WriteFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "tasks.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// RunsDirIsEmpty reports whether nothing was written under
// .openrecord/runs/ — a refused `run start` must leave no trace.
func RunsDirIsEmpty(t *testing.T, repo string) bool {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(repo, ".openrecord", "runs"))
	if err != nil {
		return os.IsNotExist(err)
	}
	return len(entries) == 0
}

// OpenTaskFixture is execFixture with a --reason run whose one task is
// in_progress — the state every "during a task" guarantee is about.
func OpenTaskFixture(t *testing.T) (repo, runID string) {
	t.Helper()
	repo = ExecFixture(t)
	runID = Decode[RunStartOutput](t, MustRun(t, repo, "run", "start", "--reason", "work in progress")).Run.ID
	input := TaskListJSON(t, []map[string]any{
		{"id": "work", "title": "Some work", "records": []string{}, "depends_on": []string{}},
	})
	MustRun(t, repo, "run", "tasks", "set", runID, "--file", WriteFile(t, input))
	MustRun(t, repo, "run", "task", "start", runID, "work")
	return repo, runID
}

// WorktreeOf reads the worktree run.json records for runID.
func WorktreeOf(t *testing.T, repo, runID string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repo, ".openrecord", "runs", runID, "run.json"))
	if err != nil {
		t.Fatal(err)
	}
	return Decode[RunJSON](t, string(raw)).Worktree
}

// StartedRun is a --reason run with one task, started.
func StartedRun(t *testing.T, repo string) RunJSON {
	t.Helper()
	r := Decode[RunStartOutput](t, MustRun(t, repo, "run", "start", "--reason", "close me")).Run
	MustRun(t, repo, "run", "tasks", "set", r.ID, "--tasks", `[{"id":"work","title":"Work","records":[],"depends_on":[]}]`)
	MustRun(t, repo, "run", "task", "start", r.ID, "work")
	return r
}
