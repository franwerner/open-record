package runs

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/franwerner/open-record/internal/check"
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
	"github.com/franwerner/open-record/internal/verify"
)

func isGapKind(kind string) bool {
	for _, known := range store.GapKinds {
		if known == kind {
			return true
		}
	}
	return false
}

// validateEvidence checks one `--evidence` ref: a record path, a
// `record#anchor` (the record must exist and declare that anchor), or a
// `file:line` (the file must exist in the repository). A ref with no `#`
// and no trailing `:<number>` is read as a plain record path.
func validateEvidence(repo, ref string) error {
	if target, anchor, hasAnchor := strings.Cut(ref, "#"); hasAnchor {
		_, _, record, err := verify.ResolveRecord(repo, target)
		if err != nil {
			return finding.Errorf(finding.CodeGapEvidenceInvalid, "--evidence %q: %v", ref, err)
		}
		anchor = strings.TrimSpace(anchor)
		if anchor == "" || !containsString(check.Anchors(record.Body), anchor) {
			return finding.Errorf(finding.CodeGapEvidenceInvalid, "--evidence %q: %q is not an anchor on %s", ref, anchor, target)
		}
		return nil
	}
	if filePath, line, hasColon := strings.Cut(ref, ":"); hasColon {
		if _, numErr := strconv.Atoi(strings.TrimSpace(line)); numErr == nil {
			full := filepath.Join(repo, filepath.FromSlash(filePath))
			if _, statErr := os.Stat(full); statErr != nil {
				return finding.Errorf(finding.CodeGapEvidenceInvalid, "--evidence %q: %s does not exist", ref, filePath)
			}
			return nil
		}
	}
	if _, _, _, err := verify.ResolveRecord(repo, ref); err != nil {
		return finding.Errorf(finding.CodeGapEvidenceInvalid, "--evidence %q does not resolve to a record, a record#anchor, or a file:line: %v", ref, err)
	}
	return nil
}

// AddGapInput is `run gap add`, its flag values as given (untrimmed).
type AddGapInput struct {
	Repo, Main string
	RunID      string
	ID         string
	Question   string
	Kind       string
	Record     string
	Evidence   []string
	Blocks     []string
}

// AddGap registers a gap in an open run: every field validated, its
// evidence resolved in the run's worktree, and the tasks it blocks moved to
// blocked. The blocked records' compliance is written before the gap, and
// put back if the gap cannot be saved.
func AddGap(d Deps, in AddGapInput) (store.Gap, error) {
	runID := in.RunID
	run, err := store.LoadRun(in.Main, runID)
	if err != nil {
		return store.Gap{}, err
	}
	if err := requireOpenRun(run); err != nil {
		return store.Gap{}, err
	}
	// Evidence (a record, an anchor, a file:line) is resolved where the
	// run works: its worktree.
	work, err := workRepo(in.Repo, run)
	if err != nil {
		return store.Gap{}, err
	}

	gapID := strings.TrimSpace(in.ID)
	if !store.ValidID(gapID) {
		return store.Gap{}, finding.Errorf(finding.CodeUsage, "run gap add needs --id, a valid gap id")
	}
	if _, statErr := os.Stat(filepath.Join(in.Main, filepath.FromSlash(store.GapFilePath(runID, gapID)))); statErr == nil {
		return store.Gap{}, finding.Errorf(finding.CodeGapDuplicate, "%q already exists in run %q", gapID, runID)
	}

	question := strings.TrimSpace(in.Question)
	if question == "" {
		return store.Gap{}, finding.Errorf(finding.CodeUsage, "run gap add needs --question")
	}

	kind := strings.TrimSpace(in.Kind)
	if !isGapKind(kind) {
		return store.Gap{}, finding.Errorf(finding.CodeGapKindInvalid, "--kind %q is not one of %s", kind, strings.Join(store.GapKinds, ", "))
	}

	record := strings.TrimSpace(in.Record)
	canonicalRecord := ""
	switch kind {
	case store.GapKindMissing:
		if record != "" {
			return store.Gap{}, finding.Errorf(finding.CodeGapRecordMissing, "--kind missing names no record; found %q", record)
		}
	default:
		if record == "" {
			return store.Gap{}, finding.Errorf(finding.CodeGapRecordMissing, "--kind %s needs --record", kind)
		}
		resolved, _, _, err := verify.ResolveRecord(work, record)
		if err != nil {
			return store.Gap{}, finding.Errorf(finding.CodeGapRecordNotFound, "--record %q: %v", record, err)
		}
		canonicalRecord = resolved
	}

	evidence := in.Evidence
	if len(evidence) == 0 {
		return store.Gap{}, finding.Errorf(finding.CodeGapEvidenceInvalid, "run gap add needs --evidence, one or more refs")
	}
	for _, ref := range evidence {
		if err := validateEvidence(work, ref); err != nil {
			return store.Gap{}, err
		}
	}

	blocks := in.Blocks
	tasks, tasksErr := store.LoadTasks(in.Main, runID)
	if tasksErr != nil && !store.IsTasksUndeclared(tasksErr) {
		return store.Gap{}, tasksErr
	}
	for _, taskID := range blocks {
		if _, ok := tasks.Get(taskID); !ok {
			return store.Gap{}, finding.Errorf(finding.CodeGapBlocksNotFound, "--blocks %q is not a task in run %q", taskID, runID)
		}
		execution, err := store.LoadTaskExecution(in.Main, runID, taskID)
		if err != nil {
			return store.Gap{}, err
		}
		if execution.State == store.TaskDone {
			return store.Gap{}, finding.Errorf(finding.CodeGapBlocksNotFound, "--blocks %q is already done; a gap cannot block a finished task", taskID)
		}
	}

	// The blocked records' compliance (task 22) is prepared and validated
	// before anything is written, and written before the gap: a failure
	// leaves no gap and compliance as it was.
	pending, err := prepareGapBlocked(d, work, tasks, blocks, gapBlock(kind, canonicalRecord, question))
	if err != nil {
		return store.Gap{}, err
	}
	if err := writeCompliance(work, pending); err != nil {
		return store.Gap{}, err
	}

	gap := store.Gap{
		ID: gapID, Question: question, Kind: kind, Record: record,
		Evidence: evidence, Blocks: blocks, State: store.GapStateOpen,
	}
	if err := gap.Save(in.Main, runID); err != nil {
		restoreCompliance(work, pending)
		return store.Gap{}, err
	}

	// A blocked task's own execution record is what moves — never its
	// definition in tasks.json, which this command never touches. A task
	// with no execution file yet (still `pending`) gets one created here,
	// carrying `blocked` and nothing else; one already `in_progress`
	// keeps its own `started` snapshot, only its state changing.
	for _, taskID := range blocks {
		execution, err := store.LoadTaskExecution(in.Main, runID, taskID)
		if err != nil {
			return store.Gap{}, err
		}
		execution.TaskID = taskID
		execution.State = store.TaskBlocked
		if err := execution.Save(in.Main, runID); err != nil {
			return store.Gap{}, err
		}
	}
	return gap, nil
}

// GapWithRun is one entry `run gaps` reports — a gap plus the run it
// belongs to, so a caller never has to know runs/<id>/gaps/ exists to
// find one.
type GapWithRun struct {
	Run string    `json:"run"`
	Gap store.Gap `json:"gap"`
}

// OpenGaps lists every open gap across every run, by run id then gap id.
func OpenGaps(main string) ([]GapWithRun, error) {
	runIDs, err := store.RunIDs(main)
	if err != nil {
		return nil, err
	}
	sort.Strings(runIDs)

	gaps := []GapWithRun{}
	for _, runID := range runIDs {
		gapIDs, idErr := store.GapIDs(main, runID)
		if idErr != nil {
			return nil, idErr
		}
		sort.Strings(gapIDs)
		for _, gapID := range gapIDs {
			gap, loadErr := store.LoadGap(main, runID, gapID)
			if loadErr != nil {
				return nil, loadErr
			}
			if gap.State != store.GapStateOpen {
				continue
			}
			gaps = append(gaps, GapWithRun{Run: runID, Gap: gap})
		}
	}
	return gaps, nil
}

// ResolveGapInput is `run gap resolve`; Record is `--record` as given.
type ResolveGapInput struct {
	Repo, Main string
	RunID      string
	GapID      string
	Record     string
}

// ResolveGap marks an open gap resolved by an accepted record and puts
// every task it alone blocked back to pending. It works on an ended run
// too: a closed run's gaps are what a person defines before the next one.
func ResolveGap(in ResolveGapInput) (store.Gap, error) {
	runID, gapID := in.RunID, in.GapID
	// Resolving stays possible once the run has ended: a closed run's gaps
	// are exactly what a person defines before the next run.
	if _, err := store.LoadRun(in.Main, runID); err != nil {
		return store.Gap{}, err
	}
	gap, err := store.LoadGap(in.Main, runID, gapID)
	if err != nil {
		return store.Gap{}, err
	}
	if gap.State != store.GapStateOpen {
		return store.Gap{}, finding.Errorf(finding.CodeUsage, "%q is %q, not open", gapID, gap.State)
	}

	record := strings.TrimSpace(in.Record)
	if record == "" {
		return store.Gap{}, finding.Errorf(finding.CodeUsage, "run gap resolve needs --record")
	}
	_, _, resolvedRecord, err := verify.ResolveRecord(in.Repo, record)
	if err != nil {
		return store.Gap{}, finding.Errorf(finding.CodeGapRecordNotFound, "--record %q: %v", record, err)
	}
	if resolvedRecord.Status != store.Accepted {
		return store.Gap{}, finding.Errorf(finding.CodeGapRecordNotAccepted, "--record %q is %q, not accepted", record, resolvedRecord.Status)
	}

	gap.State = store.GapStateResolved
	gap.ResolvedBy = record
	if err := gap.Save(in.Main, runID); err != nil {
		return store.Gap{}, err
	}

	// A task this gap blocked goes back to `pending` in its own execution
	// record — never in tasks.json, which this command never touches —
	// unless another still-open gap also blocks it.
	if len(gap.Blocks) > 0 {
		gapIDs, idErr := store.GapIDs(in.Main, runID)
		if idErr != nil {
			return store.Gap{}, idErr
		}
		stillBlocked := map[string]bool{}
		for _, otherID := range gapIDs {
			if otherID == gapID {
				continue
			}
			other, loadErr := store.LoadGap(in.Main, runID, otherID)
			if loadErr != nil {
				return store.Gap{}, loadErr
			}
			if other.State != store.GapStateOpen {
				continue
			}
			for _, taskID := range other.Blocks {
				stillBlocked[taskID] = true
			}
		}
		for _, taskID := range gap.Blocks {
			if stillBlocked[taskID] {
				continue
			}
			execution, err := store.LoadTaskExecution(in.Main, runID, taskID)
			if err != nil {
				return store.Gap{}, err
			}
			if execution.State != store.TaskBlocked {
				continue
			}
			execution.TaskID = taskID
			execution.State = store.TaskPending
			if err := execution.Save(in.Main, runID); err != nil {
				return store.Gap{}, err
			}
		}
	}
	return gap, nil
}
