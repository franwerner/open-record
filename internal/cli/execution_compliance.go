package cli

import (
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/franwerner/open-record/internal/check"
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/governance"
	"github.com/franwerner/open-record/internal/infra/git"
	"github.com/franwerner/open-record/internal/store"
	"github.com/franwerner/open-record/internal/verify"
)

// Task 22: a run is the only way `compliance` is written. `run task done`
// derives each record's event from what the run's tasks actually did, and
// `run gap add` writes `blocked`; both write in the run's own worktree, so
// the events travel in the run's commit and PR. See docs/reference/cli-verify.md#compliance.

// pendingCompliance is one compliance file a command is about to write:
// already loaded, checked and validated, so writing it can no longer fail
// on what it says — and what was there before, so it can be put back.
type pendingCompliance struct {
	record   string
	next     store.Compliance
	previous []byte
	existed  bool
}

// prepareComplianceEvent loads recordPath's compliance file in repo — the
// run's worktree —, checks it was not tampered with, appends event and
// validates the result, writing nothing yet.
func prepareComplianceEvent(repo, recordPath string, event store.ComplianceEvent) (pendingCompliance, error) {
	existing, loadErr := store.LoadCompliance(repo, recordPath)
	if loadErr != nil && !store.IsComplianceUndeclared(loadErr) {
		return pendingCompliance{}, loadErr
	}
	// An existing file is checked before anything appends to it, so a
	// hand-tampered one is never laundered into a hash that matches
	// again. A genuinely undeclared one has nothing to have tampered with.
	pending := pendingCompliance{record: recordPath}
	if loadErr == nil {
		if findings := store.VerifyCompliance(repo, recordPath, existing); len(findings) > 0 {
			return pendingCompliance{}, findings[0]
		}
		previous, err := os.ReadFile(compliancePathIn(repo, recordPath))
		if err != nil {
			return pendingCompliance{}, err
		}
		pending.previous, pending.existed = previous, true
	}
	existing.Events = append(existing.Events, event)
	if findings := check.ComplianceEntry(repo, existing, store.CompliancePath(recordPath)); len(findings) > 0 {
		return pendingCompliance{}, findings[0]
	}
	pending.next = existing
	return pending, nil
}

func compliancePathIn(repo, recordPath string) string {
	return filepath.Join(repo, filepath.FromSlash(store.CompliancePath(recordPath)))
}

// writeCompliance saves every pending file in repo. When one fails, the
// ones already written are put back as they were, so the command leaves
// compliance exactly as it found it.
func writeCompliance(repo string, pending []pendingCompliance) error {
	for index, item := range pending {
		if err := item.next.Save(repo, item.record); err != nil {
			restoreCompliance(repo, pending[:index])
			return Errorf(finding.CodeUsage, "write %s: %v", store.CompliancePath(item.record), err)
		}
	}
	return nil
}

// restoreCompliance puts written files back as they were before the
// command: the previous bytes, or no file at all.
func restoreCompliance(repo string, written []pendingCompliance) {
	for _, item := range written {
		target := compliancePathIn(repo, item.record)
		if item.existed {
			_ = os.WriteFile(target, item.previous, 0o644)
		} else {
			_ = os.Remove(target)
		}
	}
}

// recordBodyHash reads recordPath in repo and returns the body-hash an event
// logged against it carries.
func recordBodyHash(repo, recordPath string) (store.Record, string, error) {
	coordinate, err := store.ParseCoordinate(path.Dir(recordPath))
	if err != nil {
		return store.Record{}, "", err
	}
	record, findings := store.ReadRecord(filepath.Join(repo, store.Root, filepath.FromSlash(recordPath)), coordinate.Kind)
	if finding.HasError(findings) {
		return store.Record{}, "", findings[0]
	}
	return record, store.BodyHash(record.Body), nil
}

// changedCode reports whether a finished task changed anything outside the
// store: the run's own compliance writes live under .openrecord/ and are
// never code a task wrote.
func changedCode(files store.TaskExecutionFiles) bool {
	for _, list := range [][]string{files.Modified, files.Created, files.Deleted} {
		for _, file := range list {
			if file != store.Root && !strings.HasPrefix(file, store.Root+"/") {
				return true
			}
		}
	}
	return false
}

// prepareTaskCompliance prepares, for every record the finishing task
// covers, the event its covering tasks earned — but only once the last of
// them is done, counting the finishing one, whose completion is passed in
// because it is not saved yet. work is the run's worktree, main the
// checkout runs/ lives in. It writes nothing.
func prepareTaskCompliance(main, work, runID string, tasks []store.Task, finished store.Task, completion store.TaskCompletion) ([]pendingCompliance, error) {
	var coverage *check.Coverage
	var pending []pendingCompliance
	for _, recordPath := range finished.Records {
		var completions []store.TaskCompletion
		allDone := true
		for _, candidate := range tasks {
			if !containsString(candidate.Records, recordPath) {
				continue
			}
			if candidate.ID == finished.ID {
				completions = append(completions, completion)
				continue
			}
			execution, err := store.LoadTaskExecution(main, runID, candidate.ID)
			if err != nil {
				return nil, err
			}
			if execution.State != store.TaskDone || execution.Done == nil {
				allDone = false
				break
			}
			completions = append(completions, *execution.Done)
		}
		if !allDone {
			continue
		}

		record, bodyHash, err := recordBodyHash(work, recordPath)
		if err != nil {
			return nil, err
		}
		if coverage == nil && len(check.Anchors(record.Body)) > 0 {
			computed, _, err := check.ComputeCoverage(work)
			if err != nil {
				return nil, err
			}
			coverage = &computed
		}
		enforcing := map[string]bool{}
		matches, err := check.EnforcingChecks(work, recordPath)
		if err != nil {
			return nil, err
		}
		for _, item := range matches {
			enforcing[item.ID] = true
		}
		eventName, err := earnedEvent(work, recordPath, completions)
		if err != nil {
			return nil, err
		}
		event := store.ComplianceEvent{
			Event:        eventName,
			BodyHash:     bodyHash,
			Date:         time.Now().UTC().Format("2006-01-02"),
			VerifiedWith: earnedVerification(recordPath, record, completions, coverage, enforcing),
		}
		prepared, err := prepareComplianceEvent(work, recordPath, event)
		if err != nil {
			return nil, err
		}
		pending = append(pending, prepared)
	}
	return pending, nil
}

// earnedEvent is implemented when any covering task changed code; adopted
// when none did and the record was never fulfilled before; verified when
// none did and it already was.
func earnedEvent(work, recordPath string, completions []store.TaskCompletion) (string, error) {
	for _, completion := range completions {
		if changedCode(completion.Files) {
			return store.EventImplemented, nil
		}
	}
	existing, err := store.LoadCompliance(work, recordPath)
	if err != nil {
		if store.IsComplianceUndeclared(err) {
			return store.EventAdopted, nil
		}
		return "", err
	}
	for _, event := range existing.Events {
		if store.IsFulfilledEvent(event.Event) {
			return store.EventVerified, nil
		}
	}
	return store.EventAdopted, nil
}

// earnedVerification lists, in declaration order, what actually verified
// the record across its covering tasks — or none, alone, when nothing did.
func earnedVerification(recordPath string, record store.Record, completions []store.TaskCompletion, coverage *check.Coverage, enforcing map[string]bool) []string {
	earned := map[string]bool{}
	for _, completion := range completions {
		for _, result := range completion.Checks {
			// Only a check that enforces this very record verified it: a
			// check selected for the files the task touched may be about
			// another record entirely.
			if result.Result != "passed" || !enforcing[result.ID] {
				continue
			}
			earned[store.VerifiedWithChecks] = true
			if result.Needs != "" {
				earned[store.VerifiedWithSandbox] = true
			}
		}
		if completion.Audited {
			earned[store.VerifiedWithAudit] = true
		}
	}
	if coverage != nil && everyScenarioCovered(*coverage, recordPath, check.Anchors(record.Body)) {
		earned[store.VerifiedWithScenarios] = true
	}
	var result []string
	for _, value := range store.VerifiedWithValues {
		if earned[value] {
			result = append(result, value)
		}
	}
	if len(result) == 0 {
		return []string{store.VerifiedWithNone}
	}
	return result
}

// everyScenarioCovered reports whether every one of anchors has at least
// one annotation naming it.
func everyScenarioCovered(coverage check.Coverage, recordPath string, anchors []string) bool {
	if len(anchors) == 0 {
		return false
	}
	for _, mentions := range governance.Scenarios(coverage, recordPath, anchors) {
		if len(mentions) == 0 {
			return false
		}
	}
	return true
}

// governedFiles lists every tracked file under the components that own
// records — the code a task with no change of its own verifies its records
// against. Tracked only: a stray untracked file the task never touched is
// not the code the records govern. The store itself never.
func governedFiles(repo string, records []string) ([]string, error) {
	declared, err := store.LoadComponents(repo)
	if err != nil {
		return nil, err
	}
	paths := map[string]bool{}
	for _, recordPath := range records {
		record, _, err := recordBodyHash(repo, recordPath)
		if err != nil {
			return nil, err
		}
		coordinate, err := store.ParseCoordinate(path.Dir(recordPath))
		if err != nil {
			return nil, err
		}
		for _, id := range verify.RecordOwnerComponents(coordinate, record) {
			for _, component := range declared.Components {
				if component.ID == id {
					for _, componentPath := range component.Paths {
						paths[componentPath] = true
					}
				}
			}
		}
	}
	if len(paths) == 0 {
		return nil, nil
	}
	args := []string{"ls-files", "--cached", "--"}
	for componentPath := range paths {
		args = append(args, componentPath)
	}
	out, err := git.Output(repo, args...)
	if err != nil {
		return nil, Errorf(finding.CodeUsage, "list the files of %s: %v", strings.Join(records, ", "), err)
	}
	seen := map[string]bool{}
	var files []string
	for _, line := range strings.Split(string(out), "\n") {
		file := strings.TrimSpace(line)
		if file == "" || seen[file] || file == store.Root || strings.HasPrefix(file, store.Root+"/") {
			continue
		}
		seen[file] = true
		files = append(files, file)
	}
	sort.Strings(files)
	return files, nil
}

// gapBlock is the blocked-by entry a gap becomes in compliance: its kind,
// its record for pending and contradicts, and its question as the note for
// missing and contradicts, the two kinds compliance carries a note on.
func gapBlock(kind, record, question string) store.ComplianceBlock {
	block := store.ComplianceBlock{Kind: kind}
	switch kind {
	case store.BlockedByMissing:
		block.Note = question
	case store.BlockedByContradicts:
		block.Record, block.Note = record, question
	default:
		block.Record = record
	}
	return block
}

// prepareGapBlocked prepares `blocked`, with block, on every record of the
// tasks a gap blocks — once per record, in path order — in work, the run's
// worktree. It writes nothing.
func prepareGapBlocked(work string, tasks store.Tasks, blocked []string, block store.ComplianceBlock) ([]pendingCompliance, error) {
	seen := map[string]bool{}
	var records []string
	for _, taskID := range blocked {
		definition, ok := tasks.Get(taskID)
		if !ok {
			continue
		}
		for _, recordPath := range definition.Records {
			if !seen[recordPath] {
				seen[recordPath] = true
				records = append(records, recordPath)
			}
		}
	}
	sort.Strings(records)
	var pending []pendingCompliance
	for _, recordPath := range records {
		_, bodyHash, err := recordBodyHash(work, recordPath)
		if err != nil {
			return nil, err
		}
		event := store.ComplianceEvent{
			Event:     store.EventBlocked,
			BodyHash:  bodyHash,
			Date:      time.Now().UTC().Format("2006-01-02"),
			BlockedBy: []store.ComplianceBlock{block},
		}
		prepared, err := prepareComplianceEvent(work, recordPath, event)
		if err != nil {
			return nil, err
		}
		pending = append(pending, prepared)
	}
	return pending, nil
}

// Merge states (task 22): a closed run's compliance lives on its branch, so
// whether its work counts depends on whether that branch is merged into
// the HEAD the command runs at. Reported in a field of its own, next to the
// state run.json stores, never in place of it.
const (
	runMergeAwaiting = "awaiting"
	runMergeMerged   = "merged"
)

// runMergeState is a closed run's merge state, computed against repo's
// current HEAD on every call and never stored: a merge happens outside the
// binary, and runs/ is one for every branch of the checkout. Empty for a
// run that is not closed, and for a closed run whose branch is gone —
// deleted by `run close` because it was already merged, by hand, or a run
// from before worktrees —, which has nothing left to wait for.
func runMergeState(repo string, run store.Run) string {
	if run.State != store.RunStateClosed || run.Branch == "" {
		return ""
	}
	if _, err := gitOutput(repo, "rev-parse", "--verify", "--quiet", "refs/heads/"+run.Branch); err != nil {
		return ""
	}
	if err := git.Run("", "-C", repo, "merge-base", "--is-ancestor", run.Branch, "HEAD"); err != nil {
		return runMergeAwaiting
	}
	return runMergeMerged
}

// runHoldsRecords reports whether a run still holds the records its plan
// took: open, or closed with its work not merged into repo's HEAD yet.
func runHoldsRecords(repo string, run store.Run) bool {
	return run.State == store.RunStateOpen || runMergeState(repo, run) == runMergeAwaiting
}

// coveredScenarios is every scenario (`record#anchor`) in repo with at
// least one `@record:` annotation naming it, sorted.
func coveredScenarios(repo string) ([]string, error) {
	coverage, _, err := check.ComputeCoverage(repo)
	if err != nil {
		return nil, err
	}
	var covered []string
	for _, record := range coverage.Records {
		for _, anchor := range record.Anchors {
			if len(anchor.Mentions) > 0 {
				covered = append(covered, record.Path+"#"+anchor.Anchor)
			}
		}
	}
	sort.Strings(covered)
	return covered, nil
}

// lostScenarios is every scenario of before that repo no longer covers.
func lostScenarios(repo string, before []string) ([]string, error) {
	if len(before) == 0 {
		return nil, nil
	}
	now, err := coveredScenarios(repo)
	if err != nil {
		return nil, err
	}
	still := make(map[string]bool, len(now))
	for _, scenario := range now {
		still[scenario] = true
	}
	var lost []string
	for _, scenario := range before {
		if !still[scenario] {
			lost = append(lost, scenario)
		}
	}
	return lost, nil
}
