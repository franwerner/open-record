package verify

import (
	"fmt"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/franwerner/open-record/internal/check"
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/governance"
	"github.com/franwerner/open-record/internal/store"
)

// BlockedEntry is one record `compliance status` reports blocked, with what
// its last compliance event says blocks it.
type BlockedEntry struct {
	Path      string                  `json:"path"`
	BlockedBy []store.ComplianceBlock `json:"blocked_by"`
}

// ComplianceReport is `compliance status`'s result: each record's path
// sorted into its compliance state, the possibly-stale ones, how many are up
// to date, and — only when files were given — the file→components map those
// files resolved to.
type ComplianceReport struct {
	Unknown       []string
	Outdated      []string
	Blocked       []BlockedEntry
	PossiblyStale []string
	UpToDate      int
	Files         map[string][]string
}

// ComplianceStatus validates the whole store and reports the compliance of
// every record in it, or — when files is non-empty — of the records
// governing those files. rejected carries the store's findings when it has
// an error anywhere.
func ComplianceStatus(deps Deps, repo string, files []string) (report ComplianceReport, rejected []finding.Finding, err error) {
	// Validated first, over the whole store, exactly like impact/check
	// run/sandbox run: a report built on top of a store with an error
	// anywhere is not trustworthy.
	findings, err := check.Store(repo, store.Coordinate{}, deps.Git)
	if err != nil {
		return ComplianceReport{}, nil, err
	}
	if finding.HasError(findings) {
		return ComplianceReport{}, findings, nil
	}

	declared, err := store.LoadComponents(repo)
	if err != nil {
		return ComplianceReport{}, nil, err
	}

	var recordPaths []string
	var fileOwners map[string][]string
	if len(files) > 0 {
		owners, decisions, specs, err := governance.FilesGovernance(deps.Git, repo, files)
		if err != nil {
			return ComplianceReport{}, nil, err
		}
		fileOwners = owners
		recordPaths = GoverningRecordPaths(decisions, specs)
	} else {
		walked, _, err := store.Walk(repo, store.Coordinate{})
		if err != nil {
			return ComplianceReport{}, nil, err
		}
		for _, file := range walked {
			if file.IsIndex {
				continue
			}
			recordPaths = append(recordPaths, file.Path)
		}
		sort.Strings(recordPaths)
	}

	// possibly-stale is based on git, never on dates (clocks differ, a
	// rebase rewrites dates with no content change) — see
	// docs/reference/cli-verify.md#compliance. A repository that is not a git repository
	// at all has no committed/uncommitted distinction to read it off, so
	// it is simply never reported rather than guessed at or refused.
	gitRepo := IsGitRepo(deps, repo)
	var uncommitted []string
	if gitRepo {
		uncommitted, err = GitUncommitted(deps, repo)
		if err != nil {
			return ComplianceReport{}, nil, err
		}
	}
	diffCache := map[string][]string{}

	report = ComplianceReport{
		Unknown: []string{}, Outdated: []string{}, Blocked: []BlockedEntry{}, PossiblyStale: []string{},
	}
	for _, recordPath := range recordPaths {
		coordinate, parseErr := store.ParseCoordinate(path.Dir(recordPath))
		if parseErr != nil {
			continue
		}
		full := filepath.Join(repo, store.Root, filepath.FromSlash(recordPath))
		record, readFindings := store.ReadRecord(full, coordinate.Kind)
		if finding.HasError(readFindings) {
			// validate already ran clean above; this is defensive only.
			continue
		}

		components := RecordOwnerComponents(coordinate, record)

		state, compliance, stale, err := ComplianceSnapshot(deps, repo, declared, recordPath, record.BodyHash, components, gitRepo, uncommitted, diffCache)
		if err != nil {
			return ComplianceReport{}, nil, err
		}

		switch state {
		case store.StateUnknown:
			report.Unknown = append(report.Unknown, recordPath)
		case store.StateOutdated:
			report.Outdated = append(report.Outdated, recordPath)
		case store.StateBlocked:
			last, _ := compliance.Last()
			report.Blocked = append(report.Blocked, BlockedEntry{Path: recordPath, BlockedBy: last.BlockedBy})
		case store.StateUpToDate:
			report.UpToDate++
		}

		if stale {
			report.PossiblyStale = append(report.PossiblyStale, recordPath)
		}
	}
	report.Files = fileOwners
	return report, nil, nil
}

// ResolveRecord resolves ref to a canonical store path and reads the
// record there — the same resolution governance.LoadRef uses, failing the
// same usage-error way impact's own argument resolution does
// (finding.CodeRecordNotFound) for a syntactically plausible but
// nonexistent path.
func ResolveRecord(repo, ref string) (canonical string, coordinate store.Coordinate, record store.Record, err error) {
	resolved, ok := check.ResolveRecordRef(ref)
	if !ok {
		return "", store.Coordinate{}, store.Record{}, finding.Errorf(finding.CodeRecordNotFound, "%q does not resolve to a record", ref)
	}
	coordinate, parseErr := store.ParseCoordinate(path.Dir(resolved))
	if parseErr != nil {
		return "", store.Coordinate{}, store.Record{}, finding.Errorf(finding.CodeRecordNotFound, "%q does not resolve to a record", ref)
	}
	full := filepath.Join(repo, store.Root, filepath.FromSlash(resolved))
	rec, findings := store.ReadRecord(full, coordinate.Kind)
	if finding.HasError(findings) {
		return "", store.Coordinate{}, store.Record{}, finding.Errorf(finding.CodeRecordNotFound, "%q does not resolve to a record: %s", ref, findings[0].Message)
	}
	return resolved, coordinate, rec, nil
}

// IsGitRepo reports whether repo is a git repository — the same existence
// check internal/annotation's own git fallback (gitFiles) uses.
func IsGitRepo(deps Deps, repo string) bool {
	return deps.Git.IsRepo(repo)
}

// complianceFileRef returns the hash of the last commit that touched a
// record's compliance file — possibly-stale's reference point. "" with no
// error means that file has never been committed: there is no committed
// baseline yet to compare "since" against, so the committed half of
// possibly-stale is skipped for that record; its uncommitted half (working
// tree against HEAD) is still checked unconditionally, since that is never
// relative to a commit in the first place.
func complianceFileRef(deps Deps, repo, recordPath string) (string, error) {
	rel := store.CompliancePath(recordPath)
	out, err := deps.Git.Output(repo, "log", "-1", "--format=%H", "--", filepath.FromSlash(rel))
	if err != nil {
		return "", fmt.Errorf("git log %s: %w", rel, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// gitDiffNames lists every file that differs between ref and HEAD.
func gitDiffNames(deps Deps, repo, ref string) ([]string, error) {
	out, err := deps.Git.Output(repo, "diff", "--name-only", ref+"..HEAD", "--")
	if err != nil {
		return nil, fmt.Errorf("git diff %s..HEAD: %w", ref, err)
	}
	return nonEmptyGitLines(string(out), 0), nil
}

// GitUncommitted lists every file `git status --porcelain` reports —
// tracked-modified and untracked alike, outside .openrecord/ — the
// uncommitted half of possibly-stale.
func GitUncommitted(deps Deps, repo string) ([]string, error) {
	out, err := deps.Git.Output(repo, "status", "--porcelain", "--untracked-files=all")
	if err != nil {
		return nil, fmt.Errorf("git status: %w", err)
	}
	return nonEmptyGitLines(string(out), 3), nil
}

// nonEmptyGitLines splits git output into lines, dropping empty ones and
// cutting the first skip characters off every remaining line (a porcelain
// status line's two-letter code and the space after it). A path under
// store.Root is dropped too: `.openrecord/` is store metadata, not code any
// component owns, and root's own path (".") would otherwise match it —
// every compliance file this very command writes, and every record's own
// body, would then flag `root` as possibly-stale on its own writes. See
// internal/annotation's own scan, which excludes exactly the same thing for
// exactly the same reason.
func nonEmptyGitLines(output string, skip int) []string {
	var files []string
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimRight(line, "\r")
		if len(line) <= skip {
			continue
		}
		trimmed := strings.TrimSpace(line[skip:])
		if trimmed == "" {
			continue
		}
		if trimmed == store.Root || strings.HasPrefix(trimmed, store.Root+"/") {
			continue
		}
		files = append(files, trimmed)
	}
	return files
}

// RecordOwnerComponents returns the component(s) possibly_stale compares
// a changed file's owner against: a decision's component is the folder it
// is filed under (closed by containment, same as everywhere else); a
// spec's are the ones its frontmatter names. Shared by `compliance
// status` and `run start`'s plan.json (task 15), so both read a record's
// own component the same way.
func RecordOwnerComponents(coordinate store.Coordinate, record store.Record) []string {
	if coordinate.Kind == store.Decisions && coordinate.Depth() > 0 {
		return []string{coordinate.Segments[0]}
	}
	return record.Components
}

// ComplianceSnapshot computes one record's compliance state and its
// possibly_stale flag — the exact pair `compliance status` reports for
// every record, shared so a caller building a different report (`run
// start`'s plan.json, task 15) computes the identical snapshot rather than
// re-deriving it. gitRepo, uncommitted and diffCache are computed once by
// the caller and shared across every record, the same way ComplianceStatus
// shares them across its own loop.
func ComplianceSnapshot(deps Deps, repo string, declared store.Components, recordPath, bodyHash string, components []string,
	gitRepo bool, uncommitted []string, diffCache map[string][]string,
) (state string, compliance store.Compliance, stale bool, err error) {
	compliance, loadErr := store.LoadCompliance(repo, recordPath)
	state = store.StateUnknown
	if loadErr == nil {
		state = store.ComplianceState(compliance.Events, bodyHash)
	} else if !store.IsComplianceUndeclared(loadErr) {
		return "", store.Compliance{}, false, loadErr
	}
	if state != store.StateUnknown && gitRepo {
		stale, err = possiblyStale(deps, repo, declared, recordPath, components, uncommitted, diffCache)
		if err != nil {
			return "", store.Compliance{}, false, err
		}
	}
	return state, compliance, stale, nil
}

// possiblyStale reports whether any file in uncommitted, or any file that
// changed since the compliance file's own last commit, has components as
// its most specific owner (store.Components.OwnerOf — the longest-prefix
// match, never "every owner" the way impact --files reads it: see
// docs/reference/cli-verify.md#compliance for why this is deliberately narrower). diffCache
// memoizes gitDiffNames by reference commit, since several records logged
// in the same commit share the same reference.
func possiblyStale(deps Deps, repo string, declared store.Components, recordPath string, components []string, uncommitted []string, diffCache map[string][]string) (bool, error) {
	wanted := map[string]bool{}
	for _, id := range components {
		wanted[strings.ToLower(strings.TrimSpace(id))] = true
	}
	matches := func(files []string) bool {
		for _, file := range files {
			owner, ok := declared.OwnerOf(file)
			if ok && wanted[strings.ToLower(owner)] {
				return true
			}
		}
		return false
	}

	if matches(uncommitted) {
		return true, nil
	}

	ref, err := complianceFileRef(deps, repo, recordPath)
	if err != nil {
		return false, err
	}
	if ref == "" {
		return false, nil
	}
	changed, cached := diffCache[ref]
	if !cached {
		changed, err = gitDiffNames(deps, repo, ref)
		if err != nil {
			return false, err
		}
		diffCache[ref] = changed
	}
	return matches(changed), nil
}
