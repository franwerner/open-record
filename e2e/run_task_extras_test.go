package e2e

import (
	"strings"
	"testing"
)

// Task 18: `run status` names the gaps blocking each blocked task, and a
// task may declare the files it expects to touch, which `run task done`
// compares with what it touched — warning, never blocking.

type runStatusTasksJSON struct {
	Tasks struct {
		Items []struct {
			ID            string   `json:"id"`
			State         string   `json:"state"`
			BlockedBy     []string `json:"blocked_by"`
			ExpectedFiles []string `json:"expected_files"`
		} `json:"items"`
	} `json:"tasks"`
}

func statusItem(t *testing.T, repo, id, taskID string) (state string, blockedBy, expected []string) {
	t.Helper()
	status := decode[runStatusTasksJSON](t, mustRun(t, repo, "run", "status", id))
	for _, item := range status.Tasks.Items {
		if item.ID == taskID {
			return item.State, item.BlockedBy, item.ExpectedFiles
		}
	}
	t.Fatalf("no task %s in run %s", taskID, id)
	return "", nil, nil
}

func addGap(t *testing.T, repo, id, gapID string, blocks ...string) {
	t.Helper()
	args := []string{
		"run", "gap", "add", id, "--id", gapID, "--question", "Which error wins?",
		"--kind", "missing", "--evidence", complianceA,
	}
	for _, taskID := range blocks {
		args = append(args, "--blocks", taskID)
	}
	mustRun(t, repo, args...)
}

func TestRunStatusShowsTheGapsBlockingATask(t *testing.T) {
	repo := execFixture(t)
	id, _ := startRunTasks(t, repo, []string{complianceA, complianceB}, []map[string]any{
		task("a", complianceA), task("b", complianceB),
	})
	addGap(t, repo, id, "g1", "a")
	addGap(t, repo, id, "g2", "a", "b")

	if state, blockedBy, _ := statusItem(t, repo, id, "a"); state != "blocked" || strings.Join(blockedBy, ",") != "g1,g2" {
		t.Errorf("task a = %s blocked by %v, want blocked by g1,g2", state, blockedBy)
	}
	if _, blockedBy, _ := statusItem(t, repo, id, "b"); strings.Join(blockedBy, ",") != "g2" {
		t.Errorf("task b blocked by %v, want g2", blockedBy)
	}

	// A resolved gap no longer counts.
	mustRun(t, repo, "run", "gap", "resolve", id, "g1", "--record", complianceB)
	if _, blockedBy, _ := statusItem(t, repo, id, "a"); strings.Join(blockedBy, ",") != "g2" {
		t.Errorf("task a blocked by %v after g1 was resolved, want g2", blockedBy)
	}
	mustRun(t, repo, "run", "gap", "resolve", id, "g2", "--record", complianceB)
	if state, blockedBy, _ := statusItem(t, repo, id, "a"); state != "pending" || blockedBy != nil {
		t.Errorf("task a = %s blocked by %v once every gap is resolved, want pending with no blocked_by", state, blockedBy)
	}
}

func TestRunTasksSetTakesExpectedFiles(t *testing.T) {
	repo := execFixture(t)
	start := decode[runStartOutput](t, mustRun(t, repo, "run", "start", "--scope", complianceA))
	tasks := []map[string]any{{
		"id": "a", "title": "a", "records": []string{complianceA}, "depends_on": []string{},
		"expected_files": []string{"src/api/handlers/a.go", "src/api/handlers/b.go"},
	}}
	mustRun(t, repo, "run", "tasks", "set", start.Run.ID, "--tasks", taskListJSON(t, tasks))

	if _, _, expected := statusItem(t, repo, start.Run.ID, "a"); strings.Join(expected, ",") != "src/api/handlers/a.go,src/api/handlers/b.go" {
		t.Errorf("expected_files = %v, want the two declared files", expected)
	}

	for name, bad := range map[string]string{"absolute": "/etc/passwd", "escaping": "../outside.go", "empty": " "} {
		t.Run(name, func(t *testing.T) {
			tasks[0]["expected_files"] = []string{bad}
			code, stdout, stderr := run(t, repo, "run", "tasks", "set", start.Run.ID, "--tasks", taskListJSON(t, tasks))
			if code == exitOK {
				t.Fatalf("run tasks set accepted expected_files %q: %s", bad, stdout)
			}
			if !strings.Contains(stderr, "expected_files") {
				t.Errorf("the error does not name expected_files: %s", stderr)
			}
		})
	}
}

type taskDoneWarningsJSON struct {
	Warnings *struct {
		UnexpectedFiles []string `json:"unexpected_files"`
		UntouchedFiles  []string `json:"untouched_files"`
	} `json:"warnings"`
}

func TestRunTaskDoneWarnsAboutFilesOutsideTheExpectation(t *testing.T) {
	repo := execFixture(t)
	start := decode[runStartOutput](t, mustRun(t, repo, "run", "start", "--scope", complianceA))
	id, wt := start.Run.ID, start.Run.Worktree
	mustRun(t, repo, "run", "tasks", "set", id, "--tasks", taskListJSON(t, []map[string]any{{
		"id": "a", "title": "a", "records": []string{complianceA}, "depends_on": []string{},
		"expected_files": []string{"src/api/handlers/a.go", "src/api/handlers/b.go"},
	}}))
	mustRun(t, repo, "run", "task", "start", id, "a")
	writeIn(t, wt, "src/api/handlers/a.go", "package handlers\n")
	writeIn(t, wt, "src/api/handlers/c.go", "package handlers\n")

	out := decode[taskDoneWarningsJSON](t, mustRun(t, repo, "run", "task", "done", id, "a"))
	if out.Warnings == nil {
		t.Fatalf("run task done gave no warnings for an unexpected and an untouched file")
	}
	if got := strings.Join(out.Warnings.UnexpectedFiles, ","); got != "src/api/handlers/c.go" {
		t.Errorf("unexpected_files = %s, want src/api/handlers/c.go", got)
	}
	if got := strings.Join(out.Warnings.UntouchedFiles, ","); got != "src/api/handlers/b.go" {
		t.Errorf("untouched_files = %s, want src/api/handlers/b.go", got)
	}
	// Warned, never blocked: the task is done.
	if state, _, _ := statusItem(t, repo, id, "a"); state != "done" {
		t.Errorf("task state = %q, want done", state)
	}
}

func TestRunTaskDoneWithoutExpectedFilesWarnsNothing(t *testing.T) {
	repo := execFixture(t)
	id, wt := startRunTasks(t, repo, []string{complianceA}, []map[string]any{task("a", complianceA)})
	mustRun(t, repo, "run", "task", "start", id, "a")
	writeIn(t, wt, "src/api/handlers/a.go", "package handlers\n")

	out := decode[taskDoneWarningsJSON](t, mustRun(t, repo, "run", "task", "done", id, "a"))
	if out.Warnings != nil {
		t.Errorf("warnings = %+v for a task that declared no expected_files, want none", out.Warnings)
	}
}

func TestRunTasksSetKeepsADoneTasksExpectedFiles(t *testing.T) {
	repo := execFixture(t)
	start := decode[runStartOutput](t, mustRun(t, repo, "run", "start", "--scope", complianceA))
	tasks := []map[string]any{{
		"id": "a", "title": "a", "records": []string{complianceA}, "depends_on": []string{},
		"expected_files": []string{"src/api/handlers/a.go"},
	}}
	mustRun(t, repo, "run", "tasks", "set", start.Run.ID, "--tasks", taskListJSON(t, tasks))
	mustRun(t, repo, "run", "task", "start", start.Run.ID, "a")
	mustRun(t, repo, "run", "task", "done", start.Run.ID, "a")

	tasks[0]["expected_files"] = []string{"src/api/handlers/other.go"}
	code, stdout, stderr := run(t, repo, "run", "tasks", "set", start.Run.ID, "--tasks", taskListJSON(t, tasks))
	if code == exitOK || !strings.Contains(stderr, "task-done-immutable") {
		t.Errorf("changing a done task's expected_files = exit %d %s %s, want task-done-immutable", code, stdout, stderr)
	}
}
