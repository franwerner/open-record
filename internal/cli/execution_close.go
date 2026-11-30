package cli

import (
	"os"
	"strings"
	"time"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// Issue 20: `run close` and `run abandon` end a run and remove its
// worktree — the only two ways a worktree goes away. See docs/reference/cli-run.md#run.

// requireOpenRun refuses any task command on a run that has ended.
func requireOpenRun(run store.Run) error {
	if run.State != store.RunStateOpen {
		return Errorf(finding.CodeRunNotOpen, "run %q is %s; start a new run with `openrecord run start`", run.ID, run.State)
	}
	return nil
}

func runRunClose(env Env, args []string) error {
	return endRun(env, args, "run close", false)
}

func runRunAbandon(env Env, args []string) error {
	return endRun(env, args, "run abandon", true)
}

func endRun(env Env, args []string, name string, abandon bool) error {
	subject, rest := splitPositional(args)
	flags := flagSet(name)
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	id, err := oneArgument(name, subject, "a run id")
	if err != nil {
		return err
	}
	run, err := store.LoadRun(env.Main, id)
	if err != nil {
		return err
	}
	if err := requireOpenRun(run); err != nil {
		return err
	}

	report := map[string]any{"run": id}
	if !abandon {
		if open, err := inProgressTasks(env.Main, id); err != nil {
			return err
		} else if len(open) > 0 {
			return Errorf(finding.CodeUsage, "run %q still has a task in progress (%s): finish it with `run task done`, "+
				"or `run abandon` the run", id, strings.Join(open, ", "))
		}
	}

	if run.Worktree != "" {
		if _, statErr := os.Stat(run.Worktree); statErr == nil {
			top, err := gitOutput(run.Worktree, "rev-parse", "--show-toplevel")
			if err != nil {
				return Errorf(finding.CodeUsage, "%s: %s is not a git worktree any more: %v", name, run.Worktree, err)
			}
			if !abandon {
				if dirty, _ := gitOutput(top, "status", "--porcelain"); dirty != "" {
					return Errorf(finding.CodeUsage, "%s: the worktree %s has uncommitted changes; commit them to %s first "+
						"(or `run abandon` to discard them):\n%s", name, top, run.Branch, dirty)
				}
			}
			removeArgs := []string{"worktree", "remove", top}
			if abandon {
				removeArgs = []string{"worktree", "remove", "--force", top}
			}
			if out, err := gitCombined(env.Main, removeArgs...); err != nil {
				return Errorf(finding.CodeUsage, "%s: git worktree remove failed: %v: %s", name, err, out)
			}
			report["worktree_removed"] = top
		}
		if run.Branch != "" {
			switch {
			case abandon:
				_, _ = gitCombined(env.Main, "branch", "-D", run.Branch)
				report["branch_deleted"] = run.Branch
			default:
				if merged, _ := gitOutput(env.Main, "branch", "--merged", "HEAD", "--list", run.Branch); merged != "" {
					if out, err := gitCombined(env.Main, "branch", "-d", run.Branch); err != nil {
						return Errorf(finding.CodeUsage, "%s: delete merged branch %s: %v: %s", name, run.Branch, err, out)
					}
					report["branch_deleted"] = run.Branch
				} else {
					report["branch_kept"] = run.Branch
				}
			}
		}
	}

	run.State = store.RunStateClosed
	if abandon {
		run.State = store.RunStateAbandoned
	}
	run.Ended = time.Now().UTC().Format("2006-01-02")
	if err := run.Save(env.Main); err != nil {
		return err
	}
	report["state"] = run.State
	return env.WriteJSON(report)
}

// inProgressTasks lists the run's tasks whose execution is in_progress.
func inProgressTasks(main, runID string) ([]string, error) {
	tasks, err := store.LoadTasks(main, runID)
	if err != nil {
		if store.IsTasksUndeclared(err) {
			return nil, nil
		}
		return nil, err
	}
	var open []string
	for _, task := range tasks.Tasks {
		execution, err := store.LoadTaskExecution(main, runID, task.ID)
		if err != nil {
			return nil, err
		}
		if execution.State == store.TaskInProgress {
			open = append(open, task.ID)
		}
	}
	return open, nil
}

// runWorkRepo is the repository a run's tasks work in: its worktree, read
// from run.json, whichever checkout the command was run from — or, for a
// run started before worktrees existed, the repository the command runs
// against. A worktree run.json names that no longer exists is an error,
// never a silent fall back to the main checkout.
func runWorkRepo(env Env, run store.Run) (string, error) {
	if run.Worktree == "" {
		return env.Repo, nil
	}
	if info, err := os.Stat(run.Worktree); err != nil || !info.IsDir() {
		return "", Errorf(finding.CodeUsage, "run %q works in %s, which no longer exists; `run abandon` it", run.ID, run.Worktree)
	}
	return run.Worktree, nil
}
