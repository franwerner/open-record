package e2e

// Issue 20, step 4: the gate judges each file by the repository it belongs
// to. Editing code in run A's worktree needs a task of run A in progress;
// the main checkout never has one, so code there is always denied; and the
// store-write refusal holds in the run's worktree only, so a person can
// still resolve gaps in the main checkout while a run works.

import (
	"path/filepath"
	"strings"
	"testing"
)

func hookDecisionFor(t *testing.T, project, path string) hookDecision {
	t.Helper()
	return hookCheckFromProject(t, project, project, "Write", map[string]string{"file_path": path})
}

func TestGateFollowsTheFilesOwnWorktree(t *testing.T) {
	repo := execFixture(t)
	a := startedRun(t, repo) // run A, task "work" in progress
	b := decode[runStartOutput](t, mustRun(t, repo, "run", "start", "--reason", "run b")).Run

	inA := filepath.Join(a.Worktree, "src", "api", "x.go")
	inB := filepath.Join(b.Worktree, "src", "api", "x.go")
	inMain := filepath.Join(repo, "src", "api", "x.go")

	for _, project := range []string{repo, a.Worktree} {
		if got := hookDecisionFor(t, project, inA); got.HookSpecificOutput.PermissionDecision != "allow" {
			t.Errorf("session at %s, file in run A's worktree with A's task open: %q (%s), want allow",
				project, got.HookSpecificOutput.PermissionDecision, got.HookSpecificOutput.PermissionDecisionReason)
		}
		if got := hookDecisionFor(t, project, inB); got.HookSpecificOutput.PermissionDecision != "deny" {
			t.Errorf("session at %s, file in run B's worktree with only A's task open: %q, want deny",
				project, got.HookSpecificOutput.PermissionDecision)
		}
		got := hookDecisionFor(t, project, inMain)
		if got.HookSpecificOutput.PermissionDecision != "deny" {
			t.Errorf("session at %s, file in the main checkout: %q, want deny", project, got.HookSpecificOutput.PermissionDecision)
		}
		if !strings.Contains(got.HookSpecificOutput.PermissionDecisionReason, "worktree") {
			t.Errorf("the main-checkout denial does not point at the run's worktree: %s", got.HookSpecificOutput.PermissionDecisionReason)
		}
	}
}

func TestStoreWritesAreRefusedOnlyInTheRunsWorktree(t *testing.T) {
	repo := execFixture(t)
	a := startedRun(t, repo)
	args := []string{
		"check", "add", "lint", "--command", "true",
		"--justified-by", "decisions/api/structure/decision-a.md",
		"--enforces", "decisions/api/structure/decision-a.md",
	}

	if code, _, stderr := run(t, a.Worktree, args...); code == exitOK || !strings.Contains(stderr, "store-write-during-task") {
		t.Errorf("check add in run A's worktree with A's task open: exit %d, %s; want store-write-during-task", code, stderr)
	}
	mustRun(t, repo, args...) // the main checkout is not where the task works
}
