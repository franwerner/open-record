package verify

import (
	"sort"
	"strings"

	"github.com/franwerner/open-record/internal/check"
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/governance"
	"github.com/franwerner/open-record/internal/store"
)

// CheckResult is one check's own entry in `check run`'s `checks` list:
// its id, the command actually run (after any `{files}` substitution),
// whether it passed, how long it took, and — only when the check declares
// one — the sandbox it needs. There is deliberately no output field: a
// failed check reports only that it failed (13b's "Decidido"); capturing
// and returning what it printed is left to the follow-up task that adds
// logs-by-id.
type CheckResult struct {
	ID      string  `json:"id"`
	Command string  `json:"command"`
	Result  string  `json:"result"`
	Seconds float64 `json:"seconds"`
	Needs   string  `json:"needs,omitempty"`
	// Reason is set only on a "skipped" result — `run task done` (task
	// 15) skipping a check whose command takes `{files}` when nothing
	// changed, rather than running it against an empty substitution.
	// `check run` itself never sets this.
	Reason string `json:"reason,omitempty"`
}

// SandboxBringUpReport is one sandbox's own section of `check run`'s
// `sandboxes` list — only its id and the steps bringing it up (and
// tearing it down) took, never a `because`: `check run` is not reporting
// why that sandbox is relevant, only that it had to bring one up to run
// the checks that needed it.
type SandboxBringUpReport struct {
	ID    string       `json:"id"`
	Steps []StepResult `json:"steps"`
}

// CheckRunOutput is `check run`'s top level: `files` only with `--files`,
// `checks` always, `sandboxes` only when at least one was brought up.
type CheckRunOutput struct {
	Files     map[string][]string    `json:"files,omitempty"`
	Checks    []CheckResult          `json:"checks"`
	Sandboxes []SandboxBringUpReport `json:"sandboxes,omitempty"`
}

// CheckRunInput is what `check run` was asked: one declared check by ID,
// the checks governing Files, or the one check by ID run over Files.
// PerChange keeps only the selected checks whose command takes `{files}`.
type CheckRunInput struct {
	ID        string
	Files     []string
	PerChange bool
}

// CheckRun validates the whole store, selects the checks in, and runs them
// through ExecuteChecks. rejected carries the store's findings when it has
// an error anywhere — nothing runs against such a store; passed is false
// when any selected check failed.
func CheckRun(deps Deps, repo string, in CheckRunInput) (output CheckRunOutput, passed bool, rejected []finding.Finding, err error) {
	// Validated first, over the whole store, exactly like impact — nothing
	// runs against a store with an error anywhere in it.
	findings, err := check.Store(repo, store.Coordinate{}, deps.Git)
	if err != nil {
		return CheckRunOutput{}, false, nil, err
	}
	if finding.HasError(findings) {
		return CheckRunOutput{}, false, findings, nil
	}

	var fileOwners map[string][]string
	var governingDecisions map[string][]governance.FileDecisionRef
	var governingSpecs []governance.FileSpecRef
	if len(in.Files) > 0 {
		fileOwners, governingDecisions, governingSpecs, err = governance.FilesGovernance(deps.Git, repo, in.Files)
		if err != nil {
			return CheckRunOutput{}, false, nil, err
		}
	}

	var selected []store.Check
	if in.ID != "" {
		declared, err := store.LoadChecks(repo)
		if err != nil {
			if store.IsChecksUndeclared(err) {
				return CheckRunOutput{}, false, nil, finding.Errorf(finding.CodeUsage, "check run: %q is not declared", in.ID)
			}
			return CheckRunOutput{}, false, nil, err
		}
		item, ok := declared.Get(in.ID)
		if !ok {
			return CheckRunOutput{}, false, nil, finding.Errorf(finding.CodeUsage, "check run: %q is not declared", in.ID)
		}
		if store.OnChange(item.Command) && len(in.Files) == 0 {
			return CheckRunOutput{}, false, nil, finding.Errorf(finding.CodeUsage, "%s needs --files", in.ID)
		}
		selected = []store.Check{item}
	} else {
		selected, err = GoverningChecks(repo, GoverningRecordPaths(governingDecisions, governingSpecs))
		if err != nil {
			return CheckRunOutput{}, false, nil, err
		}
	}

	if in.PerChange {
		filtered := make([]store.Check, 0, len(selected))
		for _, item := range selected {
			if store.OnChange(item.Command) {
				filtered = append(filtered, item)
			}
		}
		selected = filtered
	}

	results, sandboxReports, allPassed, err := ExecuteChecks(deps, repo, selected, in.Files)
	if err != nil {
		return CheckRunOutput{}, false, nil, err
	}
	return CheckRunOutput{Files: fileOwners, Checks: results, Sandboxes: sandboxReports}, allPassed, nil, nil
}

// shellQuote wraps value in single quotes, escaping any single quote it
// already contains — the one quoting rule `sh -c` needs so a substituted
// file path survives a space or any other shell metacharacter in it intact.
func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

// substituteFiles replaces every `{files}` in command with files, each
// shell-quoted and space-separated — never with nothing, even when files is
// empty, because a command silently losing its `{files}` token would run
// over the whole project and report "passed" about something it never
// touched. Callers only ever call this once they have already confirmed
// files is non-empty for a command that contains `{files}` at all.
func substituteFiles(command string, files []string) string {
	quoted := make([]string, 0, len(files))
	for _, file := range files {
		quoted = append(quoted, shellQuote(file))
	}
	return strings.ReplaceAll(command, "{files}", strings.Join(quoted, " "))
}

// GoverningRecordPaths flattens governance.FilesGovernance's decisions and
// specs into one sorted, deduplicated list of record paths — "any record
// governing these files", the exact union `check run --files` selects checks
// against and `sandbox run --files` selects sandboxes' `needs` against.
func GoverningRecordPaths(decisions map[string][]governance.FileDecisionRef, specs []governance.FileSpecRef) []string {
	seen := map[string]bool{}
	var paths []string
	add := func(path string) {
		if !seen[path] {
			seen[path] = true
			paths = append(paths, path)
		}
	}
	for _, items := range decisions {
		for _, item := range items {
			add(item.Path)
		}
	}
	for _, item := range specs {
		add(item.Path)
	}
	sort.Strings(paths)
	return paths
}

// GoverningChecks returns every declared check whose `enforces` covers any
// of paths, deduplicated by id and sorted — the same per-reference
// resolution check.EnforcingChecks already performs for one record,
// unioned here over the whole governing set a block of files resolves to.
func GoverningChecks(repo string, paths []string) ([]store.Check, error) {
	seen := map[string]bool{}
	var result []store.Check
	for _, path := range paths {
		matches, err := check.EnforcingChecks(repo, path)
		if err != nil {
			return nil, err
		}
		for _, item := range matches {
			if !seen[item.ID] {
				seen[item.ID] = true
				result = append(result, item)
			}
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}

// ExecuteChecks is `check run`'s own engine, shared with `run task done`
// (task 15) so it runs checks through the exact same lifecycle rather than
// reimplementing it: grouped by needed sandbox rather than run in one flat
// pass, so every check that needs the same sandbox shares one
// bring-up/tear-down cycle, run exactly once, even though the returned
// results are re-sorted by id afterwards to keep the reported order
// deterministic. Checks needing no sandbox at all run first, in id order;
// each needed sandbox then comes up once, in sandbox-id order, runs every
// check that needs it (in id order), and always tears back down before the
// next one — see docs/reference/cli-verify.md#check for why this reads "by check id" rather
// than literally interleaving every check in one global id-ordered pass.
func ExecuteChecks(deps Deps, repo string, selected []store.Check, files []string) ([]CheckResult, []SandboxBringUpReport, bool, error) {
	var standalone []store.Check
	needed := map[string][]store.Check{}
	var sandboxIDs []string
	for _, item := range selected {
		if item.Needs == "" {
			standalone = append(standalone, item)
			continue
		}
		if _, seen := needed[item.Needs]; !seen {
			sandboxIDs = append(sandboxIDs, item.Needs)
		}
		needed[item.Needs] = append(needed[item.Needs], item)
	}
	sort.Strings(sandboxIDs)

	var sandboxes store.Sandboxes
	if len(sandboxIDs) > 0 {
		var err error
		sandboxes, err = store.LoadSandboxes(repo)
		if err != nil && !store.IsSandboxesUndeclared(err) {
			return nil, nil, false, err
		}
	}

	results := make([]CheckResult, 0, len(selected))
	allPassed := true

	effectiveCommand := func(item store.Check) string {
		if store.OnChange(item.Command) {
			return substituteFiles(item.Command, files)
		}
		return item.Command
	}

	runOne := func(item store.Check) {
		command := effectiveCommand(item)
		elapsed, err := runCommand(deps, repo, command)
		result := "passed"
		if err != nil {
			result = "failed"
			allPassed = false
		}
		results = append(results, CheckResult{ID: item.ID, Command: command, Result: result, Seconds: elapsed, Needs: item.Needs})
	}

	failWithoutRunning := func(item store.Check) {
		results = append(results, CheckResult{ID: item.ID, Command: effectiveCommand(item), Result: "failed", Needs: item.Needs})
		allPassed = false
	}

	for _, item := range standalone {
		runOne(item)
	}

	var sandboxReports []SandboxBringUpReport
	for _, sandboxID := range sandboxIDs {
		checksHere := append([]store.Check{}, needed[sandboxID]...)
		sort.Slice(checksHere, func(i, j int) bool { return checksHere[i].ID < checksHere[j].ID })

		sandbox, ok := sandboxes.Get(sandboxID)
		if !ok {
			// CheckEntry's own validation already refuses a dangling
			// `needs` before this could ever be reached; guarded anyway
			// rather than trusting that invariant blindly.
			for _, item := range checksHere {
				failWithoutRunning(item)
			}
			continue
		}

		// Brought up and torn down directly, never through sandboxCycle:
		// the sandbox has to stay up while checksHere actually run, and
		// sandboxCycle's own stop happens unconditionally before its call
		// ever returns — exactly the lifecycle `sandbox run` wants
		// (bring up, exercise, tear down, nothing else runs in between)
		// but the wrong one here, where the checks themselves are what
		// should run against it before it comes down.
		steps, setupOK := sandboxBringUp(deps, repo, sandbox)
		steps, upOK := sandboxWaitReady(deps, steps, sandbox, setupOK)
		if upOK {
			for _, item := range checksHere {
				runOne(item)
			}
		} else {
			for _, item := range checksHere {
				failWithoutRunning(item)
			}
		}
		stopStep, _ := sandboxTearDown(deps, repo, sandbox)
		steps = append(steps, stopStep)
		sandboxReports = append(sandboxReports, SandboxBringUpReport{ID: sandboxID, Steps: steps})
	}

	sort.Slice(results, func(i, j int) bool { return results[i].ID < results[j].ID })
	return results, sandboxReports, allPassed, nil
}
