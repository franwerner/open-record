package runs

import (
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/franwerner/open-record/internal/check"
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/governance"
	"github.com/franwerner/open-record/internal/store"
	"github.com/franwerner/open-record/internal/verify"
)

// Task 15's core: `openrecord run` — a unit of work, never a session: one
// scope, one plan, one set of tasks, eventually one PR. See
// docs/reference/cli-run.md#run.

// DefaultRunLimit caps how many records a bare `run start` takes from the
// roadmap's wave 0 (task 21): small enough that the run's PR is reviewed in
// one sitting, and counted in records because that is the one size the
// binary can measure without guessing.
const DefaultRunLimit = 5

// StartInput is `run start` once its arguments are parsed and validated: at
// most one of Scope (`--scope`, raw) and a given Reason; with neither, the
// run takes up to Limit records of the roadmap's wave 0.
type StartInput struct {
	Repo, Main  string
	Scope       []string
	Reason      string
	ReasonGiven bool
	Limit       int
	// SessionEnv is CLAUDE_CODE_SESSION_ID, the session the run adopts.
	SessionEnv string
}

// StartOutput is the run `run start` opened and its plan.
type StartOutput struct {
	Run  store.Run
	Plan store.Plan
}

// Start opens a run: it validates the whole store, resolves the run's
// records (scope, roadmap, or none for a reason), computes the plan, and
// only then creates the run's worktree and writes run.json and plan.json —
// removing all of them again if a later write fails.
func Start(d Deps, in StartInput) (StartOutput, error) {
	fromRoadmap := len(in.Scope) == 0 && !in.ReasonGiven

	// Validated first, over the whole store, exactly like impact/compliance
	// status: a plan built on top of a store with an error anywhere is not
	// trustworthy.
	findings, err := check.Store(in.Repo, store.Coordinate{}, d.Git)
	if err != nil {
		return StartOutput{}, err
	}
	if finding.HasError(findings) {
		return StartOutput{}, Refusal{Report: map[string]any{"scope": in.Scope, "findings": findings}}
	}

	// A --reason run has no records behind it: its plan is empty, and the
	// checks `run task done` runs come from the files a task touches alone.
	// A bare run takes its records from the roadmap, and its scope is
	// exactly the records it took.
	plan := store.Plan{Records: []store.PlanRecord{}, OutsideScope: []store.OutsideScopeRecord{}}
	scope := []string{}
	if !in.ReasonGiven {
		var records []string
		if fromRoadmap {
			if records, err = nextFromRoadmap(d, in.Repo, in.Main, in.Limit); err != nil {
				return StartOutput{}, err
			}
			scope = records
		} else {
			if records, err = resolveScope(in.Repo, in.Scope); err != nil {
				return StartOutput{}, err
			}
			scope = in.Scope
		}
		if plan, err = buildPlan(d, in.Repo, records); err != nil {
			return StartOutput{}, err
		}
	}

	// Every run works in its own worktree (issue 20), which needs git and a
	// commit to branch from.
	commit := GitHeadCommit(d, in.Repo)
	if commit == "" {
		return StartOutput{}, finding.Errorf(finding.CodeUsage,
			"run start needs a git repository with at least one commit: every run works in its own git worktree")
	}

	run := store.Run{
		ID:      store.NewRunID(d.Clock.Now()),
		Scope:   scope,
		Reason:  in.Reason,
		Commit:  commit,
		State:   store.RunStateOpen,
		Created: d.today(),
	}
	worktree, err := planRunWorktree(d, in.Repo, in.Main, run.ID)
	if err != nil {
		return StartOutput{}, err
	}
	// Nothing is written until everything above has already succeeded —
	// an invalid scope or a store error fails the whole `run start` with
	// nothing on disk — and if anything from here on fails, the worktree,
	// its branch and the run's own directory are all removed again.
	if err := createRunWorktree(d, in.Repo, worktree); err != nil {
		return StartOutput{}, err
	}
	run.Worktree, run.Branch = worktree.Repo, worktree.Branch
	if err := run.Save(in.Main); err != nil {
		removeRunWorktree(d, in.Repo, worktree)
		return StartOutput{}, err
	}
	if err := plan.Save(in.Main, run.ID); err != nil {
		removeRunWorktree(d, in.Repo, worktree)
		_ = os.RemoveAll(filepath.Join(in.Main, filepath.FromSlash(store.RunDir(run.ID))))
		return StartOutput{}, err
	}
	adoptSession(in.Main, run.ID, SessionIDFrom("", in.SessionEnv))

	return StartOutput{Run: run, Plan: plan}, nil
}

// nextFromRoadmap is a bare `run start`'s scope: up to limit records of the
// roadmap's wave 0, in path order, leaving out those an open run already
// holds. It never mixes waves — a run implementing a record together with
// something that waits on it drags a mistake in the first into the second
// — and refuses, saying why, when there is nothing to take.
func nextFromRoadmap(d Deps, repo, main string, limit int) ([]string, error) {
	result, err := computeRoadmap(d, repo, main)
	if err != nil {
		return nil, err
	}
	if len(result.Waves) == 0 {
		if len(result.Blocked) > 0 {
			return nil, finding.Errorf(finding.CodeRoadmapEmpty,
				"run start: nothing to take, every record left is blocked (%d); `openrecord run roadmap` shows what blocks each one",
				len(result.Blocked))
		}
		return nil, finding.Errorf(finding.CodeRoadmapEmpty,
			"run start: nothing to take, every accepted decision and spec is up to date (see `openrecord run roadmap`); use --reason for a change no record stands behind")
	}
	var records []string
	holders := map[string]bool{}
	for _, entry := range result.Waves[0] {
		if entry.Run != "" {
			holders[entry.Run] = true
			continue
		}
		if len(records) < limit {
			records = append(records, entry.Path)
		}
	}
	if len(records) == 0 {
		ids := make([]string, 0, len(holders))
		for id := range holders {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		return nil, finding.Errorf(finding.CodeRoadmapEmpty,
			"run start: nothing to take, every record in the roadmap's wave 0 is already in an open run or one awaiting merge (%s); finish, merge or abandon it first, see `openrecord run roadmap`",
			strings.Join(ids, ", "))
	}
	return records, nil
}

// resolveScope resolves `--scope`'s raw values — each either a record path
// (ending in `.md`) or a group coordinate — into the union of every record
// under them, deduplicated and sorted. Any value that does not resolve at
// all fails the whole call; it never writes anything itself, which is what
// lets `run start` compute a plan fully before touching disk.
func resolveScope(repo string, scopePaths []string) ([]string, error) {
	seen := map[string]bool{}
	var records []string
	for _, raw := range scopePaths {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		if strings.HasSuffix(trimmed, ".md") {
			coordinate, slug, err := store.RecordLocation(repo, trimmed)
			if err != nil {
				return nil, finding.Errorf(finding.CodeScopeNotFound, "--scope %q does not name a record: %v", trimmed, err)
			}
			full := filepath.Join(coordinate.Dir(repo), slug+".md")
			if _, statErr := os.Stat(full); statErr != nil {
				return nil, finding.Errorf(finding.CodeScopeNotFound, "--scope %q does not exist", trimmed)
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
			return nil, finding.Errorf(finding.CodeScopeNotFound, "--scope %q is not a valid coordinate: %v", trimmed, err)
		}
		if coordinate.IsRoot() {
			return nil, finding.Errorf(finding.CodeScopeNotFound, "--scope %q is not a coordinate inside the store", trimmed)
		}
		if _, statErr := os.Stat(coordinate.Dir(repo)); statErr != nil {
			return nil, finding.Errorf(finding.CodeScopeNotFound, "--scope %q does not exist", trimmed)
		}
		files, _, walkErr := store.Walk(repo, coordinate)
		if walkErr != nil {
			return nil, walkErr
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
	return records, nil
}

// toPlanCheckRefs re-keys governance.CheckRef into store.PlanCheckRef — the
// identical shape, duplicated only so internal/store never imports a
// feature.
func toPlanCheckRefs(refs []governance.CheckRef) []store.PlanCheckRef {
	result := make([]store.PlanCheckRef, 0, len(refs))
	for _, item := range refs {
		result = append(result, store.PlanCheckRef{ID: item.ID, Command: item.Command, Needs: item.Needs})
	}
	return result
}

// buildPlan computes plan.json's whole content for scopeRecords: every
// in-scope record's compliance snapshot (the same one `compliance status`
// computes, via verify.ComplianceSnapshot), its verified_by/scenarios (the same
// builders `impact` uses), and outside_scope.
func buildPlan(d Deps, repo string, scopeRecords []string) (store.Plan, error) {
	declared, err := store.LoadComponents(repo)
	if err != nil {
		return store.Plan{}, err
	}
	coverage, _, err := check.ComputeCoverage(repo, d.Git)
	if err != nil {
		return store.Plan{}, err
	}

	gitRepo := verify.IsGitRepo(d.verify(), repo)
	var uncommitted []string
	if gitRepo {
		uncommitted, err = verify.GitUncommitted(d.verify(), repo)
		if err != nil {
			return store.Plan{}, err
		}
	}
	diffCache := map[string][]string{}

	scopeSet := make(map[string]bool, len(scopeRecords))
	for _, recordPath := range scopeRecords {
		scopeSet[recordPath] = true
	}

	records := make([]store.PlanRecord, 0, len(scopeRecords))
	for _, recordPath := range scopeRecords {
		coordinate, parseErr := store.ParseCoordinate(path.Dir(recordPath))
		if parseErr != nil {
			return store.Plan{}, parseErr
		}
		full := filepath.Join(repo, store.Root, filepath.FromSlash(recordPath))
		record, readFindings := store.ReadRecord(full, coordinate.Kind)
		if finding.HasError(readFindings) {
			// check.Store just validated the whole repository with no
			// error; reaching this would mean the file changed on disk
			// between the two reads.
			return store.Plan{}, readFindings[0]
		}

		components := verify.RecordOwnerComponents(coordinate, record)
		state, _, stale, snapErr := verify.ComplianceSnapshot(d.verify(), repo, declared, recordPath, record.BodyHash, components, gitRepo, uncommitted, diffCache)
		if snapErr != nil {
			return store.Plan{}, snapErr
		}

		anchors := check.Anchors(record.Body)
		records = append(records, store.PlanRecord{
			Path: recordPath, Status: string(record.Status), Description: record.Description,
			BodyHash: record.BodyHash, Compliance: state, PossiblyStale: stale,
			VerifiedBy: toPlanCheckRefs(governance.VerifiedBy(repo, recordPath)),
			Scenarios:  governance.Scenarios(coverage, recordPath, anchors),
		})
	}
	sort.Slice(records, func(i, j int) bool { return records[i].Path < records[j].Path })

	outside, err := buildOutsideScope(d, repo, scopeSet, declared, gitRepo, uncommitted, diffCache)
	if err != nil {
		return store.Plan{}, err
	}

	return store.Plan{Records: records, OutsideScope: outside}, nil
}

// buildOutsideScope finds every record outside scopeSet that an in-scope
// record depends on — decisions serving an in-scope spec (served_by), and
// the full depends-on chain upward of in-scope decisions and of those
// serving decisions — keeping only the ones not known to be up to date.
//
// Decision (reported, not settled by the task document): a candidate is
// kept when its state is anything other than up_to_date, OR when it is
// up_to_date but flagged possibly_stale — "not known to be up to date right
// now" rather than only "never known to be up to date at all", since a
// possibly_stale dependency is exactly the kind of thing worth a second
// look before building on it from outside its own scope.
func buildOutsideScope(d Deps, repo string, scopeSet map[string]bool, declared store.Components,
	gitRepo bool, uncommitted []string, diffCache map[string][]string,
) ([]store.OutsideScopeRecord, error) {
	forward := check.DependsOnGraph(repo)
	neededBy := map[string]map[string]bool{}
	add := func(candidate, by string) {
		if scopeSet[candidate] {
			return
		}
		if neededBy[candidate] == nil {
			neededBy[candidate] = map[string]bool{}
		}
		neededBy[candidate][by] = true
	}
	walkUp := func(start, by string) {
		visited := map[string]bool{start: true}
		stack := append([]string{}, forward[start]...)
		for len(stack) > 0 {
			node := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if visited[node] {
				continue
			}
			visited[node] = true
			add(node, by)
			stack = append(stack, forward[node]...)
		}
	}

	for scopePath := range scopeSet {
		coordinate, parseErr := store.ParseCoordinate(path.Dir(scopePath))
		if parseErr != nil {
			continue
		}
		switch coordinate.Kind {
		case store.Specs:
			for _, decision := range check.ServedBy(repo, scopePath) {
				add(decision, scopePath)
				walkUp(decision, scopePath)
			}
		case store.Decisions:
			walkUp(scopePath, scopePath)
		}
	}

	var candidates []string
	for candidatePath := range neededBy {
		candidates = append(candidates, candidatePath)
	}
	sort.Strings(candidates)

	var result []store.OutsideScopeRecord
	for _, candidatePath := range candidates {
		coordinate, parseErr := store.ParseCoordinate(path.Dir(candidatePath))
		if parseErr != nil {
			continue
		}
		full := filepath.Join(repo, store.Root, filepath.FromSlash(candidatePath))
		record, readFindings := store.ReadRecord(full, coordinate.Kind)
		if finding.HasError(readFindings) {
			continue
		}
		components := verify.RecordOwnerComponents(coordinate, record)
		state, _, stale, snapErr := verify.ComplianceSnapshot(d.verify(), repo, declared, candidatePath, record.BodyHash, components, gitRepo, uncommitted, diffCache)
		if snapErr != nil {
			return nil, snapErr
		}
		if state == store.StateUpToDate && !stale {
			continue
		}
		var by []string
		for name := range neededBy[candidatePath] {
			by = append(by, name)
		}
		sort.Strings(by)
		result = append(result, store.OutsideScopeRecord{
			Path: candidatePath, Status: string(record.Status), Description: record.Description,
			Compliance: state, NeededBy: by,
		})
	}
	return result, nil
}

// GitHeadCommit reports the repository's current HEAD commit, or "" when
// the repository is not a git repository at all, or has no commits yet —
// run.json's own choice for "no commit to record".
func GitHeadCommit(d Deps, repo string) string {
	if !verify.IsGitRepo(d.verify(), repo) {
		return ""
	}
	out, err := d.Git.Output(repo, "rev-parse", "HEAD")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
