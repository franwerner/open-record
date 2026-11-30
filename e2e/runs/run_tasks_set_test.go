package runs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

// --- 5: `run tasks set` — coverage, containment, done-immutability,
//        state rejection, depends_on validation, and history. ---

func runTasksSetStdin(t *testing.T, repo, id, input string) (int, string, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "tasks.json")
	if err := os.WriteFile(path, []byte(input), 0o644); err != nil {
		t.Fatal(err)
	}
	return harness.Run(t, repo, "run", "tasks", "set", id, "--file", path)
}

func TestRunTasksSet(t *testing.T) {
	repo := harness.ExecFixture(t)
	start := harness.Decode[harness.RunStartOutput](t, harness.MustRun(t, repo, "run", "start", "--scope", "decisions/api/structure"))
	id := start.Run.ID

	t.Run("accepts a valid list covering the plan", func(t *testing.T) {
		input := harness.TaskListJSON(t, []map[string]any{
			{"id": "task-01", "title": "A", "records": []string{"decisions/api/structure/decision-a.md"}, "depends_on": []string{}},
			{"id": "task-02", "title": "B", "records": []string{"decisions/api/structure/decision-b.md"}, "depends_on": []string{"task-01"}},
		})
		code, stdout, stderr := runTasksSetStdin(t, repo, id, input)
		if code != harness.ExitOK {
			t.Fatalf("run tasks set exited %d: %s %s", code, stdout, stderr)
		}
		out := harness.Decode[tasksSetOutput](t, stdout)
		if len(out.Tasks) != 2 || out.Tasks[0].ID != "task-01" || out.Tasks[1].ID != "task-02" {
			t.Errorf("tasks = %+v, want task-01 and task-02's definitions", out.Tasks)
		}
		// tasks.json is definition-only now; a brand new task's state is
		// implicit (no execution file yet) — never echoed here.
		if taskExecutionExists(repo, id, "task-01") || taskExecutionExists(repo, id, "task-02") {
			t.Errorf("a new task already has an execution file; it should not until `run task start`")
		}
	})

	t.Run("rejects an uncovered plan record needing work", func(t *testing.T) {
		input := harness.TaskListJSON(t, []map[string]any{
			{"id": "only-a", "title": "A", "records": []string{"decisions/api/structure/decision-a.md"}, "depends_on": []string{}},
		})
		code, stdout, stderr := runTasksSetStdin(t, repo, id, input)
		if code == harness.ExitOK {
			t.Fatalf("run tasks set with decision-b uncovered exited 0: %s", stdout)
		}
		got := harness.Decode[harness.Finding](t, stderr)
		if got.Code != "task-coverage-missing" {
			t.Errorf("code = %q, want task-coverage-missing: %s", got.Code, stdout)
		}
	})

	t.Run("rejects a record outside the plan", func(t *testing.T) {
		input := harness.TaskListJSON(t, []map[string]any{
			{"id": "task-01", "title": "A", "records": []string{"decisions/api/structure/decision-a.md"}, "depends_on": []string{}},
			{"id": "task-02", "title": "B", "records": []string{"specs/rule/upload.md"}, "depends_on": []string{}},
		})
		code, stdout, stderr := runTasksSetStdin(t, repo, id, input)
		if code == harness.ExitOK {
			t.Fatalf("run tasks set naming a record outside the plan exited 0: %s", stdout)
		}
		got := harness.Decode[harness.Finding](t, stderr)
		if got.Code != "task-record-not-in-plan" {
			t.Errorf("code = %q, want task-record-not-in-plan: %s", got.Code, stdout)
		}
	})

	t.Run("rejects a state field in the input", func(t *testing.T) {
		input := `[{"id":"task-01","title":"A","records":["decisions/api/structure/decision-a.md"],"depends_on":[],"state":"done"}]`
		code, stdout, stderr := runTasksSetStdin(t, repo, id, input)
		if code == harness.ExitOK {
			t.Fatalf("run tasks set with a state field exited 0: %s", stdout)
		}
		got := harness.Decode[harness.Finding](t, stderr)
		if got.Code != "task-state-forbidden" {
			t.Errorf("code = %q, want task-state-forbidden: %s", got.Code, stdout)
		}
	})

	t.Run("rejects a dependency on a nonexistent task", func(t *testing.T) {
		input := harness.TaskListJSON(t, []map[string]any{
			{"id": "task-01", "title": "A", "records": []string{"decisions/api/structure/decision-a.md"}, "depends_on": []string{"ghost"}},
			{"id": "task-02", "title": "B", "records": []string{"decisions/api/structure/decision-b.md"}, "depends_on": []string{}},
		})
		code, stdout, stderr := runTasksSetStdin(t, repo, id, input)
		if code == harness.ExitOK {
			t.Fatalf("run tasks set depending on a ghost task exited 0: %s", stdout)
		}
		got := harness.Decode[harness.Finding](t, stderr)
		if got.Code != "task-depends-on-not-found" {
			t.Errorf("code = %q, want task-depends-on-not-found: %s", got.Code, stdout)
		}
	})

	t.Run("rejects a dependency cycle", func(t *testing.T) {
		input := harness.TaskListJSON(t, []map[string]any{
			{"id": "task-01", "title": "A", "records": []string{"decisions/api/structure/decision-a.md"}, "depends_on": []string{"task-02"}},
			{"id": "task-02", "title": "B", "records": []string{"decisions/api/structure/decision-b.md"}, "depends_on": []string{"task-01"}},
		})
		code, stdout, stderr := runTasksSetStdin(t, repo, id, input)
		if code == harness.ExitOK {
			t.Fatalf("run tasks set with a cycle exited 0: %s", stdout)
		}
		got := harness.Decode[harness.Finding](t, stderr)
		if got.Code != "task-depends-on-cycle" {
			t.Errorf("code = %q, want task-depends-on-cycle: %s", got.Code, stdout)
		}
	})

	t.Run("done tasks cannot be removed or modified, and history is kept", func(t *testing.T) {
		input := harness.TaskListJSON(t, []map[string]any{
			{"id": "task-01", "title": "A", "records": []string{"decisions/api/structure/decision-a.md"}, "depends_on": []string{}},
			{"id": "task-02", "title": "B", "records": []string{"decisions/api/structure/decision-b.md"}, "depends_on": []string{}},
		})
		harness.MustRun(t, repo, "run", "tasks", "set", id, "--file", harness.WriteFile(t, input))
		harness.MustRun(t, repo, "run", "task", "start", id, "task-01")
		harness.MustRun(t, repo, "run", "task", "done", id, "task-01")

		t.Run("removing task-01 is refused", func(t *testing.T) {
			input := harness.TaskListJSON(t, []map[string]any{
				{"id": "task-02", "title": "B", "records": []string{"decisions/api/structure/decision-b.md"}, "depends_on": []string{}},
			})
			code, stdout, stderr := runTasksSetStdin(t, repo, id, input)
			if code == harness.ExitOK {
				t.Fatalf("removing a done task exited 0: %s", stdout)
			}
			got := harness.Decode[harness.Finding](t, stderr)
			if got.Code != "task-done-immutable" {
				t.Errorf("code = %q, want task-done-immutable: %s", got.Code, stdout)
			}
		})

		t.Run("modifying task-01's title is refused", func(t *testing.T) {
			input := harness.TaskListJSON(t, []map[string]any{
				{"id": "task-01", "title": "Changed", "records": []string{"decisions/api/structure/decision-a.md"}, "depends_on": []string{}},
				{"id": "task-02", "title": "B", "records": []string{"decisions/api/structure/decision-b.md"}, "depends_on": []string{}},
			})
			code, stdout, stderr := runTasksSetStdin(t, repo, id, input)
			if code == harness.ExitOK {
				t.Fatalf("modifying a done task exited 0: %s", stdout)
			}
			got := harness.Decode[harness.Finding](t, stderr)
			if got.Code != "task-done-immutable" {
				t.Errorf("code = %q, want task-done-immutable: %s", got.Code, stdout)
			}
		})

		t.Run("a valid replan keeps task-01 done and records history", func(t *testing.T) {
			input := harness.TaskListJSON(t, []map[string]any{
				{"id": "task-01", "title": "A", "records": []string{"decisions/api/structure/decision-a.md"}, "depends_on": []string{}},
				{"id": "task-02", "title": "B", "records": []string{"decisions/api/structure/decision-b.md"}, "depends_on": []string{}},
				{"id": "task-03", "title": "C", "records": []string{}, "depends_on": []string{}},
			})
			out := harness.Decode[tasksSetOutput](t, harness.MustRun(t, repo, "run", "tasks", "set", id, "--file", harness.WriteFile(t, input)))
			found := false
			for _, task := range out.Tasks {
				if task.ID == "task-01" {
					found = true
				}
			}
			if !found {
				t.Errorf("tasks = %+v, want task-01 still present after a replan", out.Tasks)
			}
			// Definitions carry no state; task-01's execution — untouched
			// by `tasks set` — is what still says done.
			if execution := readTaskExecution(t, repo, id, "task-01"); execution.State != "done" {
				t.Errorf("task-01's execution state = %q after a replan, want done", execution.State)
			}

			raw, err := os.ReadFile(filepath.Join(repo, ".openrecord", "runs", id, "tasks.json"))
			if err != nil {
				t.Fatal(err)
			}
			var doc map[string]any
			if err := json.Unmarshal(raw, &doc); err != nil {
				t.Fatal(err)
			}
			history, ok := doc["history"].([]any)
			if !ok || len(history) == 0 {
				t.Errorf("tasks.json has no history after a second `tasks set`: %s", raw)
			}
		})
	})
}
