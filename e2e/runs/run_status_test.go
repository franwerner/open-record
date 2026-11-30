package runs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

// --- 4: `run status`'s drift after editing, adding and deleting records
//        in scope; plan.json itself unchanged. ---

func TestRunStatusDrift(t *testing.T) {
	repo := harness.ExecFixture(t)
	out := harness.Decode[harness.RunStartOutput](t, harness.MustRun(t, repo, "run", "start", "--scope", "decisions/api/structure"))
	id := out.Run.ID
	planPath := filepath.Join(repo, ".openrecord", "runs", id, "plan.json")
	before, err := os.ReadFile(planPath)
	if err != nil {
		t.Fatal(err)
	}

	// Drift is measured against the run's own worktree (issue 20): the
	// records it works with. Every change below lands there.
	wt := out.Run.Worktree

	// changed: edit decision-a's body.
	harness.MustRun(t, wt, "record", "edit", "decisions/api/structure/decision-a.md",
		"--section", "## Context", "--body-file", harness.AnchorsBody(t, "drift-ctx.md", "changed\n"))

	// removed: delete decision-b.
	if err := os.Remove(filepath.Join(wt, ".openrecord", "decisions", "api", "structure", "decision-b.md")); err != nil {
		t.Fatal(err)
	}

	// added: a new decision under the same scope.
	harness.MustRun(t, wt, "record", "write", "decisions/api/structure/decision-new.md",
		"--title", "New", "--description", "d", "--status", "accepted",
		"--body-file", harness.AnchorsBody(t, "drift-new.md", harness.ImpactDecisionBody()))

	status := harness.Decode[runStatusOutput](t, harness.MustRun(t, repo, "run", "status", id))
	if strings.Join(status.Drift.Changed, ",") != "decisions/api/structure/decision-a.md" {
		t.Errorf("drift.changed = %v, want decision-a.md", status.Drift.Changed)
	}
	if strings.Join(status.Drift.Removed, ",") != "decisions/api/structure/decision-b.md" {
		t.Errorf("drift.removed = %v, want decision-b.md", status.Drift.Removed)
	}
	if strings.Join(status.Drift.Added, ",") != "decisions/api/structure/decision-new.md" {
		t.Errorf("drift.added = %v, want decision-new.md", status.Drift.Added)
	}

	after, err := os.ReadFile(planPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Errorf("plan.json changed after `run status`; it must never be updated by it")
	}
}
