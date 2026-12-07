package runs

import (
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// Issue 19: every code change goes through a run, and nothing bypasses
// `run task done`. The state every guarantee here keys off is a single
// fact — whether some run has a task `in_progress` — read straight from
// the run artifacts, never from a session, a hook payload or anything
// the agent says. See docs/reference/cli-claude-code.md#hook and docs/reference/cli-run.md#run.

// OpenTask is the run and task currently `in_progress`, if any.
type OpenTask struct {
	RunID  string
	TaskID string
}

// FindOpenTask walks every run under .openrecord/runs/ and reports the
// first task whose execution is `in_progress` (runs and tasks in id
// order, so the answer is stable). A run with no tasks.json yet has no
// task to be in progress and is skipped. Any run artifact that cannot be
// read or trusted is returned as an error rather than skipped: every
// caller is a guard, and a guard that cannot tell must refuse, never
// assume the coast is clear.
func FindOpenTask(repo string) (OpenTask, bool, error) {
	ids, err := store.RunIDs(repo)
	if err != nil {
		return OpenTask{}, false, finding.Errorf(finding.CodeRunUnreadable, "read %s: %v", store.RunsDir, err)
	}
	for _, runID := range ids {
		// run.json first: a run whose own ficha cannot be trusted cannot be
		// trusted to say none of its tasks is open either.
		run, err := store.LoadRun(repo, runID)
		if err != nil {
			return OpenTask{}, false, err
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
			return OpenTask{}, false, err
		}
		for _, task := range tasks.Tasks {
			execution, err := store.LoadTaskExecution(repo, runID, task.ID)
			if err != nil {
				return OpenTask{}, false, err
			}
			if execution.State == store.TaskInProgress {
				return OpenTask{RunID: runID, TaskID: task.ID}, true, nil
			}
		}
	}
	return OpenTask{}, false, nil
}

// RefuseStoreWrite is the rule behind every command that writes a record or
// a check's configuration: it refuses, before the command does anything at
// all, while a task of the run working in repo is `in_progress`. An agent
// implementing a task must not decide what a record says (a missing
// decision becomes a gap instead), nor loosen the checks that `run task
// done` holds it to. Enforced in the binary, so it holds whether or not any
// Claude Code hook is installed. name is the refused command's own name.
func RefuseStoreWrite(d Deps, repo, name string) error {
	open, found, err := OpenTaskIn(d, repo)
	if err != nil {
		return err
	}
	if found {
		return finding.Errorf(finding.CodeStoreWriteDuringTask,
			"%s is refused while task %q of run %q is in progress: a task never writes records or changes the "+
				"checks that judge it. Finish it with `openrecord run task done %s %s`, or set a gap if it needs a "+
				"decision nobody has made, then run %s again.",
			name, open.TaskID, open.RunID, open.RunID, open.TaskID, name)
	}
	return nil
}

// OpenTaskIn is the task in progress of the run that works in workRepo —
// its worktree (issue 20), or, for a run started before worktrees existed,
// the main checkout. Only that run's task counts: a task open in run A
// never lets anything happen in run B's worktree or in the main checkout.
func OpenTaskIn(d Deps, workRepo string) (OpenTask, bool, error) {
	main := MainCheckout(d.Git, workRepo)
	ids, err := store.RunIDs(main)
	if err != nil {
		return OpenTask{}, false, finding.Errorf(finding.CodeRunUnreadable, "read %s: %v", store.RunsDir, err)
	}
	for _, runID := range ids {
		run, err := store.LoadRun(main, runID)
		if err != nil {
			return OpenTask{}, false, err
		}
		if run.State != store.RunStateOpen {
			continue
		}
		work := run.Worktree
		if work == "" {
			work = main
		}
		if !SamePath(work, workRepo) {
			continue
		}
		open, err := inProgressTasks(main, runID)
		if err != nil {
			return OpenTask{}, false, err
		}
		if len(open) > 0 {
			return OpenTask{RunID: runID, TaskID: open[0]}, true, nil
		}
	}
	return OpenTask{}, false, nil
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

// OpenRunWorktrees lists the worktrees of main's open runs, best effort:
// it only enriches a denial, so anything unreadable is simply left out.
func OpenRunWorktrees(main string) []string {
	ids, err := store.RunIDs(main)
	if err != nil {
		return nil
	}
	var worktrees []string
	for _, id := range ids {
		run, err := store.LoadRun(main, id)
		if err != nil || run.State != store.RunStateOpen || run.Worktree == "" {
			continue
		}
		worktrees = append(worktrees, run.Worktree)
	}
	return worktrees
}

// OpenRunRecords is every record in the plan of one of main's open runs
// (task 27): while a run is open, any session may read the records it is
// working on. Best effort in the safe direction: an unreadable run or plan
// grants nothing.
func OpenRunRecords(main string) map[string]bool {
	records := map[string]bool{}
	ids, err := store.RunIDs(main)
	if err != nil {
		return records
	}
	for _, id := range ids {
		run, err := store.LoadRun(main, id)
		if err != nil || run.State != store.RunStateOpen {
			continue
		}
		plan, err := store.LoadPlan(main, id)
		if err != nil {
			continue
		}
		for _, record := range plan.Records {
			records[record.Path] = true
		}
	}
	return records
}
