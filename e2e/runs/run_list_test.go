package runs

import (
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

func TestRunListShowsReasonAndWorktree(t *testing.T) {
	repo := harness.ExecFixture(t)
	r := harness.Decode[harness.RunStartOutput](t, harness.MustRun(t, repo, "run", "start", "--reason", "bump a dependency")).Run
	list := harness.Decode[struct {
		Runs []harness.RunJSON `json:"runs"`
	}](t, harness.MustRun(t, repo, "run", "list"))
	if len(list.Runs) != 1 || list.Runs[0].Reason != "bump a dependency" || list.Runs[0].Worktree != r.Worktree {
		t.Errorf("run list = %+v, want the run with its reason and worktree", list.Runs)
	}
}
