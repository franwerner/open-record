package cli

import (
	"flag"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/franwerner/open-record/internal/check"
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/governance"
	"github.com/franwerner/open-record/internal/infra/git"
	"github.com/franwerner/open-record/internal/store"
	"github.com/franwerner/open-record/internal/verify"
)

// Task 15's core: `openrecord run` — a unit of work, never a session: one
// scope, one plan, one set of tasks, eventually one PR. The rest (its own
// worktree, reviews/findings/baselines, retention, report.md) waits on
// task 18, the plan's only consumer today; see docs/reference/cli-run.md#run and the
// task document's own "Decidido al definir la tarea" for what is and is
// not built here.

// extractScope pulls `--scope` (and `-scope`, bare or `=value`) out of args
// before flag.Parse ever sees it — the identical mechanism extractFiles
// (impact.go) already uses for `--files`, renamed here because `run
// start`'s own flag is `--scope`, never `--files`.
func extractScope(args []string) (scope []string, rest []string) {
	isScopeFlag := func(arg string) bool { return arg == "--scope" || arg == "-scope" }
	addToken := func(token string) {
		for _, part := range strings.Split(token, ",") {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				scope = append(scope, trimmed)
			}
		}
	}
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case isScopeFlag(arg):
			index++
			for index < len(args) && !strings.HasPrefix(args[index], "-") {
				addToken(args[index])
				index++
			}
			index--
		case strings.HasPrefix(arg, "--scope="):
			addToken(strings.TrimPrefix(arg, "--scope="))
		case strings.HasPrefix(arg, "-scope="):
			addToken(strings.TrimPrefix(arg, "-scope="))
		default:
			rest = append(rest, arg)
		}
	}
	return scope, rest
}

// runStartOptions is `run start`'s parsed flags, `--scope` aside.
type runStartOptions struct {
	reason *string
	limit  *string
}

// defaultRunLimit caps how many records a bare `run start` takes from the
// roadmap's wave 0 (task 21): small enough that the run's PR is reviewed in
// one sitting, and counted in records because that is the one size the
// binary can measure without guessing.
const defaultRunLimit = 5

// runStartFlags registers `--scope` purely for `--help`'s benefit — the
// real parsing is extractScope's, the same split impactFlags' own
// `--files` placeholder already follows — and `--reason` and `--limit`
// for real.
func runStartFlags(flags *flag.FlagSet) runStartOptions {
	flags.Var(&repeated{}, "scope", "one or more store paths (groups or records), space-separated, repeated, or comma-separated; exclusive with --reason")
	return runStartOptions{
		reason: flags.String("reason", "", "why this run exists when no record stands behind the change (a typo, a dependency bump); exclusive with --scope"),
		limit:  flags.String("limit", strconv.Itoa(defaultRunLimit), "with neither --scope nor --reason: the most records to take from the roadmap's wave 0"),
	}
}

func runRunStart(env Env, args []string) error {
	subject, rest := splitPositional(args)
	scopeFromFlag, remaining := extractScope(rest)

	flags := flagSet("run start")
	options := runStartFlags(flags)
	if err := parseFlags(flags, remaining); err != nil {
		return err
	}
	if len(subject) > 0 {
		return Errorf(finding.CodeUsage, "run start takes no positional argument, got %s", strings.Join(subject, " "))
	}
	if leftover := flags.Args(); len(leftover) > 0 {
		return Errorf(finding.CodeUsage, "run start: unexpected argument(s): %s", strings.Join(leftover, " "))
	}
	// At most one of the two (issue 19): --scope for records to implement,
	// --reason for a code change no record stands behind. With neither, the
	// run takes the roadmap's next wave (task 21), capped by --limit.
	reason := strings.TrimSpace(*options.reason)
	reasonGiven := flagWasSet(flags, "reason")
	fromRoadmap := len(scopeFromFlag) == 0 && !reasonGiven
	switch {
	case len(scopeFromFlag) > 0 && reasonGiven:
		return Errorf(finding.CodeUsage, "run start takes --scope or --reason, never both")
	case reasonGiven && reason == "":
		return Errorf(finding.CodeUsage, "run start: --reason is empty; give a reason, or use --scope with the records to implement")
	case flagWasSet(flags, "limit") && !fromRoadmap:
		return Errorf(finding.CodeUsage, "run start: --limit only caps a run taken from the roadmap, with neither --scope nor --reason")
	}
	// Parsed here rather than by flag.Int, so a bad value is reported as
	// --limit, the way the flag is documented and written.
	limit, limitErr := strconv.Atoi(strings.TrimSpace(*options.limit))
	if limitErr != nil || limit < 1 {
		return Errorf(finding.CodeUsage, "run start: --limit must be a positive number of records, got %q", *options.limit)
	}

	// Validated first, over the whole store, exactly like impact/compliance
	// status: a plan built on top of a store with an error anywhere is not
	// trustworthy.
	findings, err := check.Store(env.Repo, store.Coordinate{})
	if err != nil {
		return err
	}
	if finding.HasError(findings) {
		if err := env.WriteJSON(map[string]any{"scope": scopeFromFlag, "findings": findings}); err != nil {
			return err
		}
		return errExitWithReport
	}

	// A --reason run has no records behind it: its plan is empty, and the
	// checks `run task done` runs come from the files a task touches alone.
	// A bare run takes its records from the roadmap, and its scope is
	// exactly the records it took.
	plan := store.Plan{Records: []store.PlanRecord{}, OutsideScope: []store.OutsideScopeRecord{}}
	scope := []string{}
	if !reasonGiven {
		var records []string
		if fromRoadmap {
			if records, err = nextFromRoadmap(env, limit); err != nil {
				return err
			}
			scope = records
		} else {
			if records, err = resolveScope(env.Repo, scopeFromFlag); err != nil {
				return err
			}
			scope = scopeFromFlag
		}
		if plan, err = buildPlan(env.Repo, records); err != nil {
			return err
		}
	}

	// Every run works in its own worktree (issue 20), which needs git and a
	// commit to branch from.
	commit := gitHeadCommit(env.Repo)
	if commit == "" {
		return Errorf(finding.CodeUsage,
			"run start needs a git repository with at least one commit: every run works in its own git worktree")
	}

	run := store.Run{
		ID:      store.NewRunID(time.Now()),
		Scope:   scope,
		Reason:  reason,
		Commit:  commit,
		State:   store.RunStateOpen,
		Created: time.Now().UTC().Format("2006-01-02"),
	}
	worktree, err := planRunWorktree(env.Repo, env.Main, run.ID)
	if err != nil {
		return err
	}
	// Nothing is written until everything above has already succeeded —
	// an invalid scope or a store error fails the whole `run start` with
	// nothing on disk — and if anything from here on fails, the worktree,
	// its branch and the run's own directory are all removed again.
	if err := createRunWorktree(env.Repo, worktree); err != nil {
		return err
	}
	run.Worktree, run.Branch = worktree.Repo, worktree.Branch
	if err := run.Save(env.Main); err != nil {
		removeRunWorktree(env.Repo, worktree)
		return err
	}
	if err := plan.Save(env.Main, run.ID); err != nil {
		removeRunWorktree(env.Repo, worktree)
		_ = os.RemoveAll(filepath.Join(env.Main, filepath.FromSlash(store.RunDir(run.ID))))
		return err
	}
	adoptSession(env.Main, run.ID)

	return env.WriteJSON(map[string]any{"run": run, "plan": plan})
}

// nextFromRoadmap is a bare `run start`'s scope: up to limit records of the
// roadmap's wave 0, in path order, leaving out those an open run already
// holds. It never mixes waves — a run implementing a record together with
// something that waits on it drags a mistake in the first into the second
// — and refuses, saying why, when there is nothing to take.
func nextFromRoadmap(env Env, limit int) ([]string, error) {
	result, err := computeRoadmap(env.Repo, env.Main)
	if err != nil {
		return nil, err
	}
	if len(result.Waves) == 0 {
		if len(result.Blocked) > 0 {
			return nil, Errorf(finding.CodeRoadmapEmpty,
				"run start: nothing to take, every record left is blocked (%d); `openrecord run roadmap` shows what blocks each one",
				len(result.Blocked))
		}
		return nil, Errorf(finding.CodeRoadmapEmpty,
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
		return nil, Errorf(finding.CodeRoadmapEmpty,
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
				return nil, Errorf(finding.CodeScopeNotFound, "--scope %q does not name a record: %v", trimmed, err)
			}
			full := filepath.Join(coordinate.Dir(repo), slug+".md")
			if _, statErr := os.Stat(full); statErr != nil {
				return nil, Errorf(finding.CodeScopeNotFound, "--scope %q does not exist", trimmed)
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
			return nil, Errorf(finding.CodeScopeNotFound, "--scope %q is not a valid coordinate: %v", trimmed, err)
		}
		if coordinate.IsRoot() {
			return nil, Errorf(finding.CodeScopeNotFound, "--scope %q is not a coordinate inside the store", trimmed)
		}
		if _, statErr := os.Stat(coordinate.Dir(repo)); statErr != nil {
			return nil, Errorf(finding.CodeScopeNotFound, "--scope %q does not exist", trimmed)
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

// toPlanCheckRefs re-keys impact's own governance.CheckRef into store.PlanCheckRef —
// the identical shape, duplicated only so internal/store never imports
// internal/cli.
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
func buildPlan(repo string, scopeRecords []string) (store.Plan, error) {
	declared, err := store.LoadComponents(repo)
	if err != nil {
		return store.Plan{}, err
	}
	coverage, _, err := check.ComputeCoverage(repo)
	if err != nil {
		return store.Plan{}, err
	}

	gitRepo := verify.IsGitRepo(verifyDeps(), repo)
	var uncommitted []string
	if gitRepo {
		uncommitted, err = verify.GitUncommitted(verifyDeps(), repo)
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
		state, _, stale, snapErr := verify.ComplianceSnapshot(verifyDeps(), repo, declared, recordPath, record.BodyHash, components, gitRepo, uncommitted, diffCache)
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

	outside, err := buildOutsideScope(repo, scopeSet, declared, gitRepo, uncommitted, diffCache)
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
func buildOutsideScope(repo string, scopeSet map[string]bool, declared store.Components,
	gitRepo bool, uncommitted []string, diffCache map[string][]string) ([]store.OutsideScopeRecord, error) {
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
		state, _, stale, snapErr := verify.ComplianceSnapshot(verifyDeps(), repo, declared, candidatePath, record.BodyHash, components, gitRepo, uncommitted, diffCache)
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

// gitHeadCommit reports the repository's current HEAD commit, or "" when
// the repository is not a git repository at all, or has no commits yet —
// run.json's own choice for "no commit to record" (reported in the task's
// final report, as the brief asked).
func gitHeadCommit(repo string) string {
	if !verify.IsGitRepo(verifyDeps(), repo) {
		return ""
	}
	out, err := git.Output(repo, "rev-parse", "HEAD")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
