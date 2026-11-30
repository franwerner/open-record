package runs

import (
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// currentScopeRecords re-resolves a run's own scope against the store as
// it stands right now, best-effort: a scope entry that no longer exists
// (a record deleted, a group folder removed) is silently skipped rather
// than failing the whole call — `run status` is a read-only report, never
// a gate, and a scope path disappearing is exactly the kind of thing
// `drift` is here to surface, not to refuse over.
func currentScopeRecords(repo string, scope []string) []string {
	seen := map[string]bool{}
	var records []string
	for _, raw := range scope {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		if strings.HasSuffix(trimmed, ".md") {
			coordinate, slug, err := store.RecordLocation(repo, trimmed)
			if err != nil {
				continue
			}
			full := filepath.Join(coordinate.Dir(repo), slug+".md")
			if _, statErr := os.Stat(full); statErr != nil {
				continue
			}
			canonical := path.Join(coordinate.String(), slug+".md")
			if !seen[canonical] {
				seen[canonical] = true
				records = append(records, canonical)
			}
			continue
		}
		coordinate, err := store.ParseCoordinate(trimmed)
		if err != nil {
			continue
		}
		if _, statErr := os.Stat(coordinate.Dir(repo)); statErr != nil {
			continue
		}
		files, _, walkErr := store.Walk(repo, coordinate)
		if walkErr != nil {
			continue
		}
		for _, file := range files {
			if file.IsIndex {
				continue
			}
			if !seen[file.Path] {
				seen[file.Path] = true
				records = append(records, file.Path)
			}
		}
	}
	sort.Strings(records)
	return records
}

// TaskStatusItem is one task's own line in `run status`'s summary:
// tasks.json's own definition (id, title, records) merged with that
// task's current execution (state, and, once `done`, the files `run
// task done` found it actually touched) — just enough to pick up where a
// run left off, never depends_on or a `done` task's own check results,
// which `run tasks set`'s echo and the task's own execution file already
// carry in full.
type TaskStatusItem struct {
	ID            string                    `json:"id"`
	Title         string                    `json:"title"`
	Records       []string                  `json:"records"`
	ExpectedFiles []string                  `json:"expected_files,omitempty"`
	State         string                    `json:"state"`
	Files         *store.TaskExecutionFiles `json:"files,omitempty"`
	// BlockedBy is the ids of the open gaps blocking a blocked task
	// (task 18), sorted; absent on every other task.
	BlockedBy []string `json:"blocked_by,omitempty"`
}

// TaskSummary is `run status`'s own section: how many tasks exist,
// how many sit in each state, and each one's own merged line.
type TaskSummary struct {
	Total   int              `json:"total"`
	ByState map[string]int   `json:"by_state,omitempty"`
	Items   []TaskStatusItem `json:"items,omitempty"`
}

// StatusOutput is `run status`: the run, its tasks, its drift since the
// plan was computed (each list never nil), and — only for a closed run
// whose branch still exists — its merge state.
type StatusOutput struct {
	Run     store.Run
	Tasks   TaskSummary
	Changed []string
	Added   []string
	Removed []string
	Merge   string
}

// Status reports one run, read only.
func Status(d Deps, repo, main, id string) (StatusOutput, error) {
	run, err := store.LoadRun(main, id)
	if err != nil {
		return StatusOutput{}, err
	}
	plan, err := store.LoadPlan(main, id)
	if err != nil {
		return StatusOutput{}, err
	}

	blocking, err := openGapsByTask(main, id)
	if err != nil {
		return StatusOutput{}, err
	}
	tasks, tasksErr := store.LoadTasks(main, id)
	summary := TaskSummary{}
	if tasksErr != nil {
		if !store.IsTasksUndeclared(tasksErr) {
			return StatusOutput{}, tasksErr
		}
	} else {
		summary.Total = len(tasks.Tasks)
		summary.ByState = map[string]int{}
		summary.Items = make([]TaskStatusItem, 0, len(tasks.Tasks))
		for _, task := range tasks.Tasks {
			execution, err := store.LoadTaskExecution(main, id, task.ID)
			if err != nil {
				return StatusOutput{}, err
			}
			item := TaskStatusItem{ID: task.ID, Title: task.Title, Records: task.Records, ExpectedFiles: task.ExpectedFiles, State: execution.State}
			if execution.State == store.TaskBlocked {
				item.BlockedBy = blocking[task.ID]
			}
			if execution.Done != nil {
				files := execution.Done.Files
				item.Files = &files
			}
			summary.Items = append(summary.Items, item)
			summary.ByState[execution.State]++
		}
	}

	// Drift is measured against the records the run actually works with:
	// its worktree's. A worktree that no longer exists falls back to the
	// repository the command runs against, so status still reports.
	work, workErr := workRepo(repo, run)
	if workErr != nil {
		work = repo
	}
	currentRecords := currentScopeRecords(work, run.Scope)
	currentSet := make(map[string]bool, len(currentRecords))
	for _, recordPath := range currentRecords {
		currentSet[recordPath] = true
	}
	planSet := make(map[string]bool, len(plan.Records))
	for _, record := range plan.Records {
		planSet[record.Path] = true
	}

	var changed, added, removed []string
	for _, record := range plan.Records {
		if !currentSet[record.Path] {
			removed = append(removed, record.Path)
			continue
		}
		coordinate, parseErr := store.ParseCoordinate(path.Dir(record.Path))
		if parseErr != nil {
			continue
		}
		full := filepath.Join(work, store.Root, filepath.FromSlash(record.Path))
		current, findings := store.ReadRecord(full, coordinate.Kind)
		if finding.HasError(findings) {
			continue
		}
		if current.BodyHash != record.BodyHash {
			changed = append(changed, record.Path)
		}
	}
	for _, recordPath := range currentRecords {
		if !planSet[recordPath] {
			added = append(added, recordPath)
		}
	}
	sort.Strings(changed)
	sort.Strings(added)
	sort.Strings(removed)

	return StatusOutput{
		Run: run, Tasks: summary,
		Changed: emptyIfNil(changed), Added: emptyIfNil(added), Removed: emptyIfNil(removed),
		// Computed against HEAD, never saved (task 22): present only for a
		// closed run whose branch still exists.
		Merge: runMergeState(d, repo, run),
	}, nil
}

// RunEntry is one run `run list` reports: just enough to tell runs apart
// and find an open one, never the plan or the tasks — `run status <id>`
// is what reports those.
type RunEntry struct {
	ID       string   `json:"id"`
	State    string   `json:"state"`
	Created  string   `json:"created"`
	Scope    []string `json:"scope"`
	Reason   string   `json:"reason,omitempty"`
	Worktree string   `json:"worktree,omitempty"`
	// Merge is a closed run's merge state against HEAD (task 22):
	// awaiting or merged, absent otherwise.
	Merge string `json:"merge,omitempty"`
}

// List reports every run under .openrecord/runs/, so a caller never has to
// know that layout to find an open one — cheap: one listing of runs/ plus
// one LoadRun per entry, no store validation and no plan or task files.
func List(d Deps, repo, main string) ([]RunEntry, error) {
	ids, err := store.RunIDs(main)
	if err != nil {
		return nil, err
	}
	sort.Strings(ids)

	runs := make([]RunEntry, 0, len(ids))
	for _, id := range ids {
		run, loadErr := store.LoadRun(main, id)
		if loadErr != nil {
			return nil, loadErr
		}
		runs = append(runs, RunEntry{ID: run.ID, State: run.State, Created: run.Created, Scope: run.Scope, Reason: run.Reason, Worktree: run.Worktree, Merge: runMergeState(d, repo, run)})
	}
	return runs, nil
}

// openGapsByTask maps every task of a run to the ids of the open gaps
// blocking it, sorted.
func openGapsByTask(main, runID string) (map[string][]string, error) {
	ids, err := store.GapIDs(main, runID)
	if err != nil {
		return nil, err
	}
	sort.Strings(ids)
	blocking := map[string][]string{}
	for _, gapID := range ids {
		gap, err := store.LoadGap(main, runID, gapID)
		if err != nil {
			return nil, err
		}
		if gap.State != store.GapStateOpen {
			continue
		}
		for _, taskID := range gap.Blocks {
			blocking[taskID] = append(blocking[taskID], gap.ID)
		}
	}
	return blocking, nil
}
