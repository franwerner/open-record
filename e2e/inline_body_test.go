package e2e

// Under `protect` a call leaves the sandbox only when every command in it is
// openrecord, so `record write --body-file <(cat <<EOF ...)` stays
// sandboxed and cannot write. --body carries the text inline instead.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRecordWriteAndEditTakeTheBodyInline(t *testing.T) {
	repo := execFixture(t)
	mustRun(t, repo, "record", "write", "decisions/api/structure/inline.md",
		"--title", "Inline", "--description", "Written with --body.", "--status", "accepted",
		"--body", impactDecisionBody())
	raw, err := os.ReadFile(filepath.Join(repo, ".openrecord", "decisions", "api", "structure", "inline.md"))
	if err != nil || !strings.Contains(string(raw), "## Decision") {
		t.Fatalf("record write --body did not write the body: %v\n%s", err, raw)
	}

	mustRun(t, repo, "record", "edit", "decisions/api/structure/inline.md",
		"--section", "## Context", "--body", "Changed inline.\n")
	raw, _ = os.ReadFile(filepath.Join(repo, ".openrecord", "decisions", "api", "structure", "inline.md"))
	if !strings.Contains(string(raw), "Changed inline.") {
		t.Errorf("record edit --section --body did not replace the section:\n%s", raw)
	}

	code, _, stderr := run(t, repo, "record", "write", "decisions/api/structure/both.md",
		"--title", "Both", "--description", "d", "--status", "accepted",
		"--body", "x", "--body-file", writeFile(t, "y"))
	if code == exitOK || !strings.Contains(stderr, "--body") {
		t.Errorf("--body with --body-file: exit %d, %s; want a usage error", code, stderr)
	}
}

func TestRunListShowsReasonAndWorktree(t *testing.T) {
	repo := execFixture(t)
	r := decode[runStartOutput](t, mustRun(t, repo, "run", "start", "--reason", "bump a dependency")).Run
	list := decode[struct {
		Runs []runJSON `json:"runs"`
	}](t, mustRun(t, repo, "run", "list"))
	if len(list.Runs) != 1 || list.Runs[0].Reason != "bump a dependency" || list.Runs[0].Worktree != r.Worktree {
		t.Errorf("run list = %+v, want the run with its reason and worktree", list.Runs)
	}
}
