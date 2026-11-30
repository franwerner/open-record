package runs

import (
	"os"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// Issue 20: `run close` and `run abandon` end a run and remove its
// worktree — the only two ways a worktree goes away. See docs/reference/cli-run.md#run.

// requireOpenRun refuses any task command on a run that has ended.
func requireOpenRun(run store.Run) error {
	if run.State != store.RunStateOpen {
		return finding.Errorf(finding.CodeRunNotOpen, "run %q is %s; start a new run with `openrecord run start`", run.ID, run.State)
	}
	return nil
}

// EndInput is `run close` (Abandon false) or `run abandon` (Abandon true);
// Name is the command's own name, which every refusal starts with.
type EndInput struct {
	Main    string
	RunID   string
	Name    string
	Abandon bool
}

// EndOutput is what ending the run did: the worktree removed, the branch
// deleted or kept (each "" when not), and the state the run ended in.
type EndOutput struct {
	WorktreeRemoved string
	BranchDeleted   string
	BranchKept      string
	State           string
}

// End ends an open run. Closing refuses a task still in progress and a
// worktree with uncommitted changes, removes the worktree and deletes the
// branch only when it is already merged; abandoning removes both whatever
// they hold.
func End(d Deps, in EndInput) (EndOutput, error) {
	name, id, abandon := in.Name, in.RunID, in.Abandon
	run, err := store.LoadRun(in.Main, id)
	if err != nil {
		return EndOutput{}, err
	}
	if err := requireOpenRun(run); err != nil {
		return EndOutput{}, err
	}

	var out EndOutput
	if !abandon {
		if open, err := inProgressTasks(in.Main, id); err != nil {
			return EndOutput{}, err
		} else if len(open) > 0 {
			return EndOutput{}, finding.Errorf(finding.CodeUsage, "run %q still has a task in progress (%s): finish it with `run task done`, "+
				"or `run abandon` the run", id, strings.Join(open, ", "))
		}
	}

	if run.Worktree != "" {
		if _, statErr := os.Stat(run.Worktree); statErr == nil {
			top, err := gitOutput(d.Git, run.Worktree, "rev-parse", "--show-toplevel")
			if err != nil {
				return EndOutput{}, finding.Errorf(finding.CodeUsage, "%s: %s is not a git worktree any more: %v", name, run.Worktree, err)
			}
			if !abandon {
				if dirty, _ := gitOutput(d.Git, top, "status", "--porcelain"); dirty != "" {
					return EndOutput{}, finding.Errorf(finding.CodeUsage, "%s: the worktree %s has uncommitted changes; commit them to %s first "+
						"(or `run abandon` to discard them):\n%s", name, top, run.Branch, dirty)
				}
			}
			removeArgs := []string{"worktree", "remove", top}
			if abandon {
				removeArgs = []string{"worktree", "remove", "--force", top}
			}
			if combined, err := gitCombined(d.Git, in.Main, removeArgs...); err != nil {
				return EndOutput{}, finding.Errorf(finding.CodeUsage, "%s: git worktree remove failed: %v: %s", name, err, combined)
			}
			out.WorktreeRemoved = top
		}
		if run.Branch != "" {
			switch {
			case abandon:
				_, _ = gitCombined(d.Git, in.Main, "branch", "-D", run.Branch)
				out.BranchDeleted = run.Branch
			default:
				if merged, _ := gitOutput(d.Git, in.Main, "branch", "--merged", "HEAD", "--list", run.Branch); merged != "" {
					if combined, err := gitCombined(d.Git, in.Main, "branch", "-d", run.Branch); err != nil {
						return EndOutput{}, finding.Errorf(finding.CodeUsage, "%s: delete merged branch %s: %v: %s", name, run.Branch, err, combined)
					}
					out.BranchDeleted = run.Branch
				} else {
					out.BranchKept = run.Branch
				}
			}
		}
	}

	run.State = store.RunStateClosed
	if abandon {
		run.State = store.RunStateAbandoned
	}
	run.Ended = d.today()
	if err := run.Save(in.Main); err != nil {
		return EndOutput{}, err
	}
	out.State = run.State
	return out, nil
}

// workRepo is the repository a run's tasks work in: its worktree, read
// from run.json, whichever checkout the command was run from — or, for a
// run started before worktrees existed, repo, the repository the command
// runs against. A worktree run.json names that no longer exists is an
// error, never a silent fall back to the main checkout.
func workRepo(repo string, run store.Run) (string, error) {
	if run.Worktree == "" {
		return repo, nil
	}
	if info, err := os.Stat(run.Worktree); err != nil || !info.IsDir() {
		return "", finding.Errorf(finding.CodeUsage, "run %q works in %s, which no longer exists; `run abandon` it", run.ID, run.Worktree)
	}
	return run.Worktree, nil
}
