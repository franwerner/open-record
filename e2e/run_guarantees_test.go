package e2e

// Issue 19: every code change goes through a run, and nothing bypasses
// `run task done`. See docs/cli.md#run-start, docs/cli.md#hook and
// implementar/19-garantia-de-ejecucion.md.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runsDirIsEmpty reports whether nothing was written under
// .openrecord/runs/ — a refused `run start` must leave no trace.
func runsDirIsEmpty(t *testing.T, repo string) bool {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(repo, ".openrecord", "runs"))
	if err != nil {
		return os.IsNotExist(err)
	}
	return len(entries) == 0
}

func TestRunStartWithReason(t *testing.T) {
	repo := execFixture(t)

	out := decode[runStartOutput](t, mustRun(t, repo, "run", "start", "--reason", "bump the HTTP client dependency"))

	if out.Run.Reason != "bump the HTTP client dependency" {
		t.Errorf("run.reason = %q, want the reason exactly as given", out.Run.Reason)
	}
	if out.Run.Scope == nil || len(out.Run.Scope) != 0 {
		t.Errorf("run.scope = %#v, want an empty list (not null)", out.Run.Scope)
	}
	if out.Run.State != "open" || out.Run.ID == "" {
		t.Errorf("run = %+v, want an open run with an id", out.Run)
	}
	if out.Plan.Records == nil || len(out.Plan.Records) != 0 {
		t.Errorf("plan.records = %#v, want an empty list (not null)", out.Plan.Records)
	}

	// Persisted, not only echoed: run status reads it back from run.json.
	raw, err := os.ReadFile(filepath.Join(repo, ".openrecord", "runs", out.Run.ID, "run.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"reason": "bump the HTTP client dependency"`) {
		t.Errorf("run.json does not carry the reason:\n%s", raw)
	}
}

func TestRunStartWithReasonCarriesATaskThroughDone(t *testing.T) {
	repo := execFixture(t)
	id := decode[runStartOutput](t, mustRun(t, repo, "run", "start", "--reason", "fix a typo")).Run.ID

	input := taskListJSON(t, []map[string]any{
		{"id": "typo", "title": "Fix the typo", "records": []string{}, "depends_on": []string{}},
	})
	mustRun(t, repo, "run", "tasks", "set", id, "--file", writeFile(t, input))
	mustRun(t, repo, "run", "task", "start", id, "typo")
	if err := os.WriteFile(filepath.Join(repo, "src", "api", "handlers", "upload.go"), []byte("package handlers\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := decode[taskActionOutput](t, mustRun(t, repo, "run", "task", "done", id, "typo"))
	if out.Task.State != "done" {
		t.Errorf("task.state = %q, want done", out.Task.State)
	}
}

func TestRunStartReasonAndScopeAreExclusive(t *testing.T) {
	cases := map[string][]string{
		"both":         {"run", "start", "--scope", "decisions/api/structure", "--reason", "something"},
		"neither":      {"run", "start"},
		"empty reason": {"run", "start", "--reason", "   "},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			repo := execFixture(t)
			code, stdout, stderr := run(t, repo, args...)
			// A command's own usage error exits 1, like every other one
			// returned after dispatch (internal/cli/cli.go's Run).
			if code != exitFailure {
				t.Fatalf("exit = %d, want %d: %s %s", code, exitFailure, stdout, stderr)
			}
			if !strings.Contains(stderr, "--scope") || !strings.Contains(stderr, "--reason") {
				t.Errorf("the error does not name both flags: %s", stderr)
			}
			if !runsDirIsEmpty(t, repo) {
				t.Errorf("a refused run start wrote under .openrecord/runs/")
			}
		})
	}
}

// openTaskFixture is execFixture with a --reason run whose one task is
// in_progress — the state every "during a task" guarantee is about.
func openTaskFixture(t *testing.T) (repo, runID string) {
	t.Helper()
	repo = execFixture(t)
	runID = decode[runStartOutput](t, mustRun(t, repo, "run", "start", "--reason", "work in progress")).Run.ID
	input := taskListJSON(t, []map[string]any{
		{"id": "work", "title": "Some work", "records": []string{}, "depends_on": []string{}},
	})
	mustRun(t, repo, "run", "tasks", "set", runID, "--file", writeFile(t, input))
	mustRun(t, repo, "run", "task", "start", runID, "work")
	return repo, runID
}

func TestStoreWritesRefusedDuringATask(t *testing.T) {
	cases := map[string][]string{
		"record write":   {"record", "write", "decisions/api/structure/decision-c.md", "--title", "C", "--description", "C.", "--status", "accepted", "--body-file", "x.md"},
		"record edit":    {"record", "edit", "decisions/api/structure/decision-a.md", "--title", "Changed"},
		"check add":      {"check", "add", "lint", "--command", "true", "--justified-by", "decisions/api/structure/decision-a.md", "--enforces", "decisions/api/structure/decision-a.md"},
		"check remove":   {"check", "remove", "lint"},
		"sandbox add":    {"sandbox", "add", "local", "--up", "true", "--down", "true"},
		"sandbox edit":   {"sandbox", "edit", "local", "--up", "false"},
		"sandbox remove": {"sandbox", "remove", "local"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			repo, runID := openTaskFixture(t)
			before := gitStatusPorcelain(t, repo)
			decisionA, err := os.ReadFile(filepath.Join(repo, ".openrecord", "decisions", "api", "structure", "decision-a.md"))
			if err != nil {
				t.Fatal(err)
			}

			code, stdout, stderr := run(t, repo, args...)
			if code != exitFailure {
				t.Fatalf("exit = %d, want %d: %s %s", code, exitFailure, stdout, stderr)
			}
			failure := decode[finding](t, stderr)
			if failure.Code != "store-write-during-task" {
				t.Errorf("code = %q, want store-write-during-task: %s", failure.Code, stderr)
			}
			for _, want := range []string{runID, "work", "run task done"} {
				if !strings.Contains(failure.Message, want) {
					t.Errorf("message does not mention %q: %s", want, failure.Message)
				}
			}

			if after := gitStatusPorcelain(t, repo); after != before {
				t.Errorf("a refused write changed the working tree:\nbefore:\n%s\nafter:\n%s", before, after)
			}
			current, err := os.ReadFile(filepath.Join(repo, ".openrecord", "decisions", "api", "structure", "decision-a.md"))
			if err != nil || string(current) != string(decisionA) {
				t.Errorf("decision-a.md changed under a refused write")
			}
		})
	}
}

func TestStoreWritesAllowedOnceTheTaskIsDone(t *testing.T) {
	repo, runID := openTaskFixture(t)
	mustRun(t, repo, "run", "task", "done", runID, "work")
	mustRun(t, repo, "check", "add", "lint", "--command", "true",
		"--justified-by", "decisions/api/structure/decision-a.md",
		"--enforces", "decisions/api/structure/decision-a.md")
}
