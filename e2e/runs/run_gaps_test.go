package runs

import (
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

// --- 8: gaps — add validates kind/record/evidence/blocks and blocks
//        tasks; `run gaps` lists open gaps across runs; resolve requires
//        an existing accepted record and frees tasks. ---

func TestRunGaps(t *testing.T) {
	repo := harness.ExecFixture(t)
	start := harness.Decode[harness.RunStartOutput](t, harness.MustRun(t, repo, "run", "start", "--scope", "decisions/api/structure"))
	id := start.Run.ID

	input := harness.TaskListJSON(t, []map[string]any{
		{"id": "task-01", "title": "A", "records": []string{"decisions/api/structure/decision-a.md"}, "depends_on": []string{}},
		{"id": "task-02", "title": "B", "records": []string{"decisions/api/structure/decision-b.md"}, "depends_on": []string{}},
	})
	harness.MustRun(t, repo, "run", "tasks", "set", id, "--file", harness.WriteFile(t, input))

	t.Run("an invalid kind is refused", func(t *testing.T) {
		code, stdout, stderr := harness.Run(t, repo, "run", "gap", "add", id,
			"--id", "bad-kind", "--question", "q", "--kind", "nonsense", "--evidence", "decisions/api/structure/decision-a.md")
		if code == harness.ExitOK {
			t.Fatalf("gap add with a bad kind exited 0: %s", stdout)
		}
		got := harness.Decode[harness.Finding](t, stderr)
		if got.Code != "gap-kind-invalid" {
			t.Errorf("code = %q, want gap-kind-invalid: %s", got.Code, stdout)
		}
	})

	t.Run("pending without --record is refused", func(t *testing.T) {
		code, stdout, stderr := harness.Run(t, repo, "run", "gap", "add", id,
			"--id", "no-record", "--question", "q", "--kind", "pending", "--evidence", "decisions/api/structure/decision-a.md")
		if code == harness.ExitOK {
			t.Fatalf("gap add pending with no --record exited 0: %s", stdout)
		}
		got := harness.Decode[harness.Finding](t, stderr)
		if got.Code != "gap-record-missing" {
			t.Errorf("code = %q, want gap-record-missing: %s", got.Code, stdout)
		}
	})

	t.Run("a nonexistent evidence file:line is refused", func(t *testing.T) {
		code, stdout, stderr := harness.Run(t, repo, "run", "gap", "add", id,
			"--id", "bad-evidence", "--question", "q", "--kind", "missing", "--evidence", "src/does-not-exist.go:1")
		if code == harness.ExitOK {
			t.Fatalf("gap add with a nonexistent evidence file exited 0: %s", stdout)
		}
		got := harness.Decode[harness.Finding](t, stderr)
		if got.Code != "gap-evidence-invalid" {
			t.Errorf("code = %q, want gap-evidence-invalid: %s", got.Code, stdout)
		}
	})

	t.Run("blocking a nonexistent task is refused", func(t *testing.T) {
		code, stdout, stderr := harness.Run(t, repo, "run", "gap", "add", id,
			"--id", "bad-blocks", "--question", "q", "--kind", "missing",
			"--evidence", "decisions/api/structure/decision-a.md", "--blocks", "ghost-task")
		if code == harness.ExitOK {
			t.Fatalf("gap add blocking a ghost task exited 0: %s", stdout)
		}
		got := harness.Decode[harness.Finding](t, stderr)
		if got.Code != "gap-blocks-not-found" {
			t.Errorf("code = %q, want gap-blocks-not-found: %s", got.Code, stdout)
		}
	})

	t.Run("a valid gap blocks its task, is listed by `run gaps`, and resolve frees it", func(t *testing.T) {
		added := harness.Decode[gapActionOutput](t, harness.MustRun(t, repo, "run", "gap", "add", id,
			"--id", "size-vs-format", "--question", "Which error wins?", "--kind", "missing",
			"--evidence", "decisions/api/structure/decision-a.md", "--blocks", "task-02"))
		if added.Gap.State != "open" {
			t.Errorf("gap.state = %q, want open", added.Gap.State)
		}

		if execution := readTaskExecution(t, repo, id, "task-02"); execution.State != "blocked" {
			t.Errorf("task-02's execution state = %q after a gap blocked it, want blocked", execution.State)
		}

		list := harness.Decode[gapsListOutput](t, harness.MustRun(t, repo, "run", "gaps"))
		found := false
		for _, entry := range list.Gaps {
			if entry.Run == id && entry.Gap.ID == "size-vs-format" {
				found = true
			}
		}
		if !found {
			t.Errorf("run gaps = %+v, missing size-vs-format in run %s", list.Gaps, id)
		}

		resolved := harness.Decode[gapActionOutput](t, harness.MustRun(t, repo, "run", "gap", "resolve", id, "size-vs-format",
			"--record", "decisions/api/structure/decision-a.md"))
		if resolved.Gap.State != "resolved" || resolved.Gap.ResolvedBy != "decisions/api/structure/decision-a.md" {
			t.Errorf("resolved gap = %+v, want state resolved and resolved_by decision-a.md", resolved.Gap)
		}

		if execution := readTaskExecution(t, repo, id, "task-02"); execution.State != "pending" {
			t.Errorf("task-02's execution state = %q after its gap resolved, want pending", execution.State)
		}

		list = harness.Decode[gapsListOutput](t, harness.MustRun(t, repo, "run", "gaps"))
		for _, entry := range list.Gaps {
			if entry.Run == id && entry.Gap.ID == "size-vs-format" {
				t.Errorf("run gaps still lists size-vs-format after it was resolved")
			}
		}
	})
}
