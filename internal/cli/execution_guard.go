package cli

import (
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// Issue 19: every code change goes through a run, and nothing bypasses
// `run task done`. The state every guarantee here keys off is a single
// fact — whether some run has a task `in_progress` — read straight from
// the run artifacts, never from a session, a hook payload or anything
// the agent says. See docs/reference/cli-claude-code.md#hook and docs/reference/cli-run.md#run.

// openTask is the run and task currently `in_progress`, if any.
type openTask struct {
	RunID  string
	TaskID string
}

// findOpenTask walks every run under .openrecord/runs/ and reports the
// first task whose execution is `in_progress` (runs and tasks in id
// order, so the answer is stable). A run with no tasks.json yet has no
// task to be in progress and is skipped. Any run artifact that cannot be
// read or trusted is returned as an error rather than skipped: every
// caller is a guard, and a guard that cannot tell must refuse, never
// assume the coast is clear.
func findOpenTask(repo string) (openTask, bool, error) {
	ids, err := store.RunIDs(repo)
	if err != nil {
		return openTask{}, false, finding.Errorf(finding.CodeRunUnreadable, "read %s: %v", store.RunsDir, err)
	}
	for _, runID := range ids {
		// run.json first: a run whose own ficha cannot be trusted cannot be
		// trusted to say none of its tasks is open either.
		run, err := store.LoadRun(repo, runID)
		if err != nil {
			return openTask{}, false, err
		}
		// An ended run holds nothing: abandoning one is exactly how a task
		// left in progress stops holding the store.
		if run.State != store.RunStateOpen {
			continue
		}
		tasks, err := store.LoadTasks(repo, runID)
		if err != nil {
			if store.IsTasksUndeclared(err) {
				continue
			}
			return openTask{}, false, err
		}
		for _, task := range tasks.Tasks {
			execution, err := store.LoadTaskExecution(repo, runID, task.ID)
			if err != nil {
				return openTask{}, false, err
			}
			if execution.State == store.TaskInProgress {
				return openTask{RunID: runID, TaskID: task.ID}, true, nil
			}
		}
	}
	return openTask{}, false, nil
}

// refuseDuringTask wraps a command that writes a record or a check's
// configuration so it refuses, before doing anything at all, while a task
// is `in_progress`: an agent implementing a task must not decide what a
// record says (a missing decision becomes a gap instead), nor loosen the
// checks that `run task done` holds it to. Enforced here, in the binary,
// so it holds whether or not any Claude Code hook is installed.
func refuseDuringTask(name string, command func(Env, []string) error) func(Env, []string) error {
	return func(env Env, args []string) error {
		open, found, err := openTaskIn(env.Repo)
		if err != nil {
			return err
		}
		if found {
			return Errorf(finding.CodeStoreWriteDuringTask,
				"%s is refused while task %q of run %q is in progress: a task never writes records or changes the "+
					"checks that judge it. Finish it with `openrecord run task done %s %s`, or set a gap if it needs a "+
					"decision nobody has made, then run %s again.",
				name, open.TaskID, open.RunID, open.RunID, open.TaskID, name)
		}
		return command(env, args)
	}
}

// openTaskIn is the task in progress of the run that works in workRepo —
// its worktree (issue 20), or, for a run started before worktrees existed,
// the main checkout. Only that run's task counts: a task open in run A
// never lets anything happen in run B's worktree or in the main checkout.
func openTaskIn(workRepo string) (openTask, bool, error) {
	main := mainCheckout(workRepo)
	ids, err := store.RunIDs(main)
	if err != nil {
		return openTask{}, false, finding.Errorf(finding.CodeRunUnreadable, "read %s: %v", store.RunsDir, err)
	}
	for _, runID := range ids {
		run, err := store.LoadRun(main, runID)
		if err != nil {
			return openTask{}, false, err
		}
		if run.State != store.RunStateOpen {
			continue
		}
		work := run.Worktree
		if work == "" {
			work = main
		}
		if !samePath(work, workRepo) {
			continue
		}
		open, err := inProgressTasks(main, runID)
		if err != nil {
			return openTask{}, false, err
		}
		if len(open) > 0 {
			return openTask{RunID: runID, TaskID: open[0]}, true, nil
		}
	}
	return openTask{}, false, nil
}

// samePath reports whether a and b name the same directory, through
// symlinks.
func samePath(a, b string) bool {
	return resolveExisting(a) == resolveExisting(b)
}
