// Task 15's core: `openrecord run` — a run's own artifacts (run.json,
// plan.json, tasks.json, gaps/*.json) under .openrecord/runs/, ignored by
// git, never records. This proves `run start`'s plan (compliance,
// possibly_stale, verified_by, scenarios, outside_scope), `run
// status`'s drift, `run tasks set`'s coverage/immutability/cycle rules
// and its history, `run task start`/`run task done` (the latter reusing
// `check run`'s own engine), gaps, the integrity hash refusing a
// hand-edited file, and that no run command ever writes under
// .openrecord/compliance/ — against the built binary and stores built
// from scratch with `openrecord` commands only. See docs/reference/cli-run.md#run.
package runs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

type (
	// taskJSON is one task's own DEFINITION — tasks.json's own shape, and
	// `run tasks set`'s own echo of it: id/title/records/depends_on only,
	// never state or files, which live in that task's own execution file
	// instead (taskExecutionJSON, below).
	taskJSON struct {
		ID        string   `json:"id"`
		Title     string   `json:"title"`
		Records   []string `json:"records"`
		DependsOn []string `json:"depends_on"`
	}
	tasksSetOutput struct {
		Run   string     `json:"run"`
		Tasks []taskJSON `json:"tasks"`
	}
	runTaskDoneCheckJSON struct {
		ID      string `json:"id"`
		Command string `json:"command"`
		Result  string `json:"result"`
		Reason  string `json:"reason,omitempty"`
		Needs   string `json:"needs,omitempty"`
	}
	runTaskDoneOutput struct {
		Run    string                 `json:"run"`
		Task   harness.TaskViewJSON   `json:"task"`
		Checks []runTaskDoneCheckJSON `json:"checks"`
	}
	// taskExecutionJSON is the on-disk shape of one task's own
	// runs/<id>/tasks/<task-id>.json — read directly in tests that need
	// to assert on state/started/done without going through a command.
	taskExecutionJSON struct {
		State   string `json:"state"`
		Started *struct {
			Date     string            `json:"date"`
			Snapshot map[string]string `json:"snapshot"`
		} `json:"started,omitempty"`
		Done *struct {
			Date  string                         `json:"date"`
			Files harness.TaskExecutionFilesJSON `json:"files"`
		} `json:"done,omitempty"`
	}
	runStatusOutput struct {
		Run   harness.RunJSON `json:"run"`
		Tasks struct {
			Total   int            `json:"total"`
			ByState map[string]int `json:"by_state"`
		} `json:"tasks"`
		Drift struct {
			Changed []string `json:"changed"`
			Added   []string `json:"added"`
			Removed []string `json:"removed"`
		} `json:"drift"`
	}
	gapJSON struct {
		ID         string   `json:"id"`
		Question   string   `json:"question"`
		Kind       string   `json:"kind"`
		Record     string   `json:"record,omitempty"`
		Evidence   []string `json:"evidence"`
		Blocks     []string `json:"blocks"`
		State      string   `json:"state"`
		ResolvedBy string   `json:"resolved_by,omitempty"`
	}
	gapActionOutput struct {
		Run string  `json:"run"`
		Gap gapJSON `json:"gap"`
	}
	gapsEntryJSON struct {
		Run string  `json:"run"`
		Gap gapJSON `json:"gap"`
	}
	gapsListOutput struct {
		Gaps []gapsEntryJSON `json:"gaps"`
	}
)

func planRecordByPath(plan harness.PlanJSON, path string) (harness.PlanRecordJSON, bool) {
	for _, record := range plan.Records {
		if record.Path == path {
			return record, true
		}
	}
	return harness.PlanRecordJSON{}, false
}

func outsideScopeByPath(plan harness.PlanJSON, path string) (harness.OutsideScopeRecordJSON, bool) {
	for _, record := range plan.OutsideScope {
		if record.Path == path {
			return record, true
		}
	}
	return harness.OutsideScopeRecordJSON{}, false
}

// --- 9: a hand-edited runs file is refused by its hash. ---

func TestRunHandEditedFileRefusedByHash(t *testing.T) {
	repo := harness.ExecFixture(t)
	start := harness.Decode[harness.RunStartOutput](t, harness.MustRun(t, repo, "run", "start", "--scope", "decisions/api/structure"))
	id := start.Run.ID

	runPath := filepath.Join(repo, ".openrecord", "runs", id, "run.json")
	raw, err := os.ReadFile(runPath)
	if err != nil {
		t.Fatal(err)
	}
	tampered := strings.Replace(string(raw), `"state": "open"`, `"state": "closed"`, 1)
	if tampered == string(raw) {
		t.Fatalf("could not find state field to tamper with in %s", raw)
	}
	if err := os.WriteFile(runPath, []byte(tampered), 0o644); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := harness.Run(t, repo, "run", "status", id)
	if code == harness.ExitOK {
		t.Fatalf("run status over a hand-edited run.json exited 0: %s", stdout)
	}
	got := harness.Decode[harness.Finding](t, stderr)
	if got.Code != "json-hash-mismatch" {
		t.Errorf("code = %q, want json-hash-mismatch: %s", got.Code, stdout)
	}

	// The file itself is untouched by the refusal.
	after, err := os.ReadFile(runPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != tampered {
		t.Errorf("run.json changed after being refused; it must be left untouched")
	}
}

// --- 10: no run command ever writes under .openrecord/compliance/. ---

// Task 22: a run writes compliance in its own worktree only — the main
// checkout learns it through the run's branch, never directly.
func TestRunNeverWritesComplianceInTheMainCheckout(t *testing.T) {
	repo := harness.ExecFixture(t)
	complianceDir := filepath.Join(repo, ".openrecord", "compliance")

	start := harness.Decode[harness.RunStartOutput](t, harness.MustRun(t, repo, "run", "start", "--scope", "decisions/api/structure"))
	id := start.Run.ID

	input := harness.TaskListJSON(t, []map[string]any{
		{"id": "task-01", "title": "A", "records": []string{"decisions/api/structure/decision-a.md"}, "depends_on": []string{}},
		{"id": "task-02", "title": "B", "records": []string{"decisions/api/structure/decision-b.md"}, "depends_on": []string{}},
	})
	harness.MustRun(t, repo, "run", "tasks", "set", id, "--file", harness.WriteFile(t, input))
	harness.MustRun(t, repo, "run", "task", "start", id, "task-01")
	harness.MustRun(t, repo, "run", "task", "done", id, "task-01")
	harness.MustRun(t, repo, "run", "status", id)
	harness.MustRun(t, repo, "run", "gaps")

	if _, err := os.Stat(complianceDir); err == nil {
		t.Errorf(".openrecord/compliance/ was created in the main checkout: a run writes it in its own worktree only")
	}

	// Confirm, independently, that the main checkout still reports both
	// records unknown until the run's branch is merged.
	status := harness.Decode[struct {
		Unknown []string `json:"unknown"`
	}](t, harness.MustRun(t, repo, "compliance", "status"))
	unknown := map[string]bool{}
	for _, path := range status.Unknown {
		unknown[path] = true
	}
	for _, want := range []string{"decisions/api/structure/decision-a.md", "decisions/api/structure/decision-b.md"} {
		if !unknown[want] {
			t.Errorf("compliance status unknown = %v, missing %q — the main checkout learns compliance only through the run's branch", status.Unknown, want)
		}
	}
}
