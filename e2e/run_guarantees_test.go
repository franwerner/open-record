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
