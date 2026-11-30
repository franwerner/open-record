package runs

import (
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

// --- 6: `run task start` — refuses on an undone dependency, and on
//        another in-progress task. ---

func TestRunTaskStart(t *testing.T) {
	repo := harness.ExecFixture(t)
	start := harness.Decode[harness.RunStartOutput](t, harness.MustRun(t, repo, "run", "start", "--scope", "decisions/api/structure"))
	id := start.Run.ID

	input := harness.TaskListJSON(t, []map[string]any{
		{"id": "task-01", "title": "A", "records": []string{"decisions/api/structure/decision-a.md"}, "depends_on": []string{}},
		{"id": "task-02", "title": "B", "records": []string{"decisions/api/structure/decision-b.md"}, "depends_on": []string{"task-01"}},
	})
	harness.MustRun(t, repo, "run", "tasks", "set", id, "--file", harness.WriteFile(t, input))

	t.Run("refuses when a dependency is not done", func(t *testing.T) {
		code, stdout, stderr := harness.Run(t, repo, "run", "task", "start", id, "task-02")
		if code == harness.ExitOK {
			t.Fatalf("starting task-02 before task-01 is done exited 0: %s", stdout)
		}
		got := harness.Decode[harness.Finding](t, stderr)
		if got.Code != "task-dependency-not-done" {
			t.Errorf("code = %q, want task-dependency-not-done: %s", got.Code, stdout)
		}
	})

	harness.MustRun(t, repo, "run", "task", "start", id, "task-01")

	t.Run("refuses when another task is already in progress", func(t *testing.T) {
		input := harness.TaskListJSON(t, []map[string]any{
			{"id": "task-01", "title": "A", "records": []string{"decisions/api/structure/decision-a.md"}, "depends_on": []string{}},
			{"id": "task-02", "title": "B", "records": []string{"decisions/api/structure/decision-b.md"}, "depends_on": []string{}},
		})
		harness.MustRun(t, repo, "run", "tasks", "set", id, "--file", harness.WriteFile(t, input))
		code, stdout, stderr := harness.Run(t, repo, "run", "task", "start", id, "task-02")
		if code == harness.ExitOK {
			t.Fatalf("starting task-02 while task-01 is in progress exited 0: %s", stdout)
		}
		got := harness.Decode[harness.Finding](t, stderr)
		if got.Code != "task-in-progress-conflict" {
			t.Errorf("code = %q, want task-in-progress-conflict: %s", got.Code, stdout)
		}
	})
}
