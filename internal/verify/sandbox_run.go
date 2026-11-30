package verify

import (
	"path/filepath"
	"sort"
	"strings"

	"github.com/franwerner/open-record/internal/check"
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/governance"
	"github.com/franwerner/open-record/internal/store"
)

// decisionPathSet is GoverningRecordPaths' decisions half alone, as a set —
// `sandbox run --files`'s `observes` is only ever a decision (validated as
// such by checkObservesTarget), so limiting it against specs too would
// just never match.
func decisionPathSet(decisions map[string][]governance.FileDecisionRef) map[string]bool {
	set := map[string]bool{}
	for _, items := range decisions {
		for _, item := range items {
			set[item.Path] = true
		}
	}
	return set
}

// governingQualityAnchors returns, for every quality spec among specs,
// every scenario anchor it declares — keyed by the spec's path. A spec
// counts as a quality spec here exactly when governance.FilesGovernance populated its
// Verification map (nil for every other spec type); its Scenarios map's
// keys are already that spec's anchors, computed the same way impact's own
// `scenarios` section is. `sandbox run --files` selects a sandbox whose
// `approximates` names one of these spec+anchor pairs.
func governingQualityAnchors(specs []governance.FileSpecRef) map[string][]string {
	result := map[string][]string{}
	for _, item := range specs {
		if item.Verification == nil {
			continue
		}
		anchors := make([]string, 0, len(item.Scenarios))
		for anchor := range item.Scenarios {
			anchors = append(anchors, anchor)
		}
		sort.Strings(anchors)
		result[item.Path] = anchors
	}
	return result
}

// ApproximatesEntry is one scenario anchor a sandbox's `approximates`
// names, paired with what that scenario's own `MEASURE` line says it is
// measuring — the only context worth carrying here, since the anchor alone
// does not say what threshold a reader should be judging the sandbox's
// output against.
type ApproximatesEntry struct {
	Anchor  string `json:"anchor"`
	Measure string `json:"measure,omitempty"`
}

// SandboxBecause is why a sandbox is relevant — reused, filled differently,
// by `sandbox run <id>` (computed against the whole store) and `sandbox
// run --files` (computed against one block of files' governance): every
// decision it `observes`, every quality anchor it `approximates`, and
// every check that `needs` it. Every field is its own omitempty: a
// sandbox entry only ever carries the keys that actually apply, never an
// empty list where a reason does not apply at all.
type SandboxBecause struct {
	Observes     []governance.RecordRef `json:"observes,omitempty"`
	Approximates []ApproximatesEntry    `json:"approximates,omitempty"`
	NeededBy     []string               `json:"needed_by,omitempty"`
}

func (b SandboxBecause) isEmpty() bool {
	return len(b.Observes) == 0 && len(b.Approximates) == 0 && len(b.NeededBy) == 0
}

// sandboxObserves resolves sandbox's `observes` decisions, each through
// check.ResolveRecordRef and governance.LoadRef the same way impact's own sections
// resolve a reference. limitTo, when non-nil, keeps only a decision
// already in that set — `sandbox run --files`'s own scoping; nil (whole
// store mode, `sandbox run <id>`) keeps every one that resolves.
func sandboxObserves(repo string, sandbox store.Sandbox, limitTo map[string]bool) []governance.RecordRef {
	var refs []governance.RecordRef
	for _, ref := range sandbox.Observes {
		canonical, ok := check.ResolveRecordRef(ref)
		if !ok {
			continue
		}
		if limitTo != nil && !limitTo[canonical] {
			continue
		}
		if resolved, ok := governance.LoadRef(repo, canonical); ok {
			refs = append(refs, resolved)
		}
	}
	sort.Slice(refs, func(i, j int) bool { return refs[i].Path < refs[j].Path })
	return refs
}

// qualityMeasures reads the quality spec at specPath fresh from disk and
// returns its anchors' MEASURE text — mirrors
// governance.SpecVerificationByPath, which reads a quality spec fresh from disk the
// same way when only its path is in hand. A read or parse failure here
// cannot happen for a spec the caller's check.Store run already validated
// with no error; it returns nil rather than trusting that invariant
// blindly.
func qualityMeasures(repo, specPath string) map[string]string {
	full := filepath.Join(repo, store.Root, filepath.FromSlash(specPath))
	record, findings := store.ReadRecord(full, store.Specs)
	if finding.HasError(findings) {
		return nil
	}
	return check.ScenarioMeasure(record.Body)
}

// sandboxApproximates resolves sandbox's `approximates` entries into the
// scenario anchors they name, each paired with that scenario's own MEASURE
// text. limitTo, when non-nil, keeps only a spec+anchor pair already in
// that governing set — `sandbox run --files`'s own scoping, built by
// governingQualityAnchors; nil (whole store mode, `sandbox run <id>`) keeps
// every approximates entry that resolves at all.
func sandboxApproximates(repo string, sandbox store.Sandbox, limitTo map[string][]string) []ApproximatesEntry {
	var entries []ApproximatesEntry
	measures := map[string]map[string]string{}
	for _, ref := range sandbox.Approximates {
		target, anchor, hasAnchor := strings.Cut(ref, "#")
		anchor = strings.TrimSpace(anchor)
		if !hasAnchor || anchor == "" {
			continue
		}
		specPath, ok := check.ResolveRecordRef(target)
		if !ok {
			continue
		}
		if limitTo != nil {
			anchors, present := limitTo[specPath]
			if !present {
				continue
			}
			found := false
			for _, candidate := range anchors {
				if candidate == anchor {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		cached, ok := measures[specPath]
		if !ok {
			cached = qualityMeasures(repo, specPath)
			measures[specPath] = cached
		}
		entries = append(entries, ApproximatesEntry{Anchor: anchor, Measure: cached[anchor]})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Anchor < entries[j].Anchor })
	return entries
}

// sandboxNeededByIDs lists every check's id (from candidates) whose `needs`
// names sandboxID, sorted.
func sandboxNeededByIDs(sandboxID string, candidates []store.Check) []string {
	var ids []string
	for _, item := range candidates {
		if strings.EqualFold(item.Needs, sandboxID) {
			ids = append(ids, item.ID)
		}
	}
	sort.Strings(ids)
	return ids
}

// wholeStoreBecause computes SandboxBecause for `sandbox run <id>`: every
// decision it observes, every anchor it approximates, and every declared
// check that needs it — across the whole store, with no files-governance
// scoping at all, since an explicit id already says which sandbox, with
// nothing left for a file list to narrow.
func wholeStoreBecause(repo string, sandbox store.Sandbox) SandboxBecause {
	allChecks, err := store.LoadChecks(repo)
	if err != nil && !store.IsChecksUndeclared(err) {
		allChecks = store.Checks{}
	}
	return SandboxBecause{
		Observes:     sandboxObserves(repo, sandbox, nil),
		Approximates: sandboxApproximates(repo, sandbox, nil),
		NeededBy:     sandboxNeededByIDs(sandbox.ID, allChecks.Checks),
	}
}

// filesBecause computes SandboxBecause for `sandbox run --files`, scoped to
// one block of files' own governance: decisionPaths (from decisionPathSet),
// qualityAnchors (from governingQualityAnchors) and governingChecks (the
// checks whose `enforces` covers a governing record) are all computed once
// by the caller and shared across every sandbox in sandbox.json.
func filesBecause(repo string, sandbox store.Sandbox, decisionPaths map[string]bool, qualityAnchors map[string][]string, governingChecks []store.Check) SandboxBecause {
	return SandboxBecause{
		Observes:     sandboxObserves(repo, sandbox, decisionPaths),
		Approximates: sandboxApproximates(repo, sandbox, qualityAnchors),
		NeededBy:     sandboxNeededByIDs(sandbox.ID, governingChecks),
	}
}

// SandboxRunEntry is one sandbox's own section of `sandbox run`'s output,
// in both its `<id>` and `--files` forms — never wrapped any further, since
// id mode writes exactly this at the top level and files mode (below)
// names it as `sandboxes`' element type.
type SandboxRunEntry struct {
	ID      string         `json:"id"`
	Because SandboxBecause `json:"because"`
	Steps   []StepResult   `json:"steps"`
}

// SandboxRunFilesOutput is `sandbox run --files`'s top level: `files` the
// same file→components map `impact --files` reports, and `sandboxes` every
// entry filesBecause found non-empty, sorted by id.
type SandboxRunFilesOutput struct {
	Files     map[string][]string `json:"files"`
	Sandboxes []SandboxRunEntry   `json:"sandboxes"`
}

// SandboxRunInput is what `sandbox run` was asked: the sandbox ids given
// positionally (exactly one is accepted), or the files whose governing
// sandboxes to run. Callers have already refused both and neither.
type SandboxRunInput struct {
	IDs   []string
	Files []string
}

// SandboxRunResult is `sandbox run`'s outcome: Entry in id mode, Files in
// files mode, and whether every cycle had nothing fail.
type SandboxRunResult struct {
	Entry *SandboxRunEntry
	Files *SandboxRunFilesOutput
	OK    bool
}

// SandboxRun validates the whole store and runs one sandbox's whole cycle
// (in.IDs) or every sandbox in.Files' governance makes relevant. rejected
// carries the store's findings when it has an error anywhere.
func SandboxRun(deps Deps, repo string, in SandboxRunInput) (result SandboxRunResult, rejected []finding.Finding, err error) {
	// Validated first, over the whole store, exactly like impact — a
	// sandbox brought up or a decision reported as `observes` against a
	// store with an error somewhere is not trustworthy.
	findings, err := check.Store(repo, store.Coordinate{}, deps.Git)
	if err != nil {
		return SandboxRunResult{}, nil, err
	}
	if finding.HasError(findings) {
		return SandboxRunResult{}, findings, nil
	}

	sandboxes, err := store.LoadSandboxes(repo)
	if err != nil && !store.IsSandboxesUndeclared(err) {
		return SandboxRunResult{}, nil, err
	}

	if len(in.IDs) > 0 {
		if len(in.IDs) > 1 {
			return SandboxRunResult{}, nil, finding.Errorf(finding.CodeUsage, "sandbox run takes one argument (an id), got %d: %s",
				len(in.IDs), strings.Join(in.IDs, " "))
		}
		id := in.IDs[0]
		item, ok := sandboxes.Get(id)
		if !ok {
			return SandboxRunResult{}, nil, finding.Errorf(finding.CodeUsage, "sandbox run: %q is not declared", id)
		}
		because := wholeStoreBecause(repo, item)
		steps, _, cycleOK := sandboxCycle(deps, repo, item, true)
		entry := SandboxRunEntry{ID: item.ID, Because: because, Steps: steps}
		return SandboxRunResult{Entry: &entry, OK: cycleOK}, nil, nil
	}

	owners, decisions, specs, err := governance.FilesGovernance(deps.Git, repo, in.Files)
	if err != nil {
		return SandboxRunResult{}, nil, err
	}
	decisionPaths := decisionPathSet(decisions)
	qualityAnchors := governingQualityAnchors(specs)
	governing, err := GoverningChecks(repo, GoverningRecordPaths(decisions, specs))
	if err != nil {
		return SandboxRunResult{}, nil, err
	}

	type candidate struct {
		sandbox store.Sandbox
		because SandboxBecause
	}
	var selected []candidate
	for _, sandbox := range sandboxes.Sandboxes {
		because := filesBecause(repo, sandbox, decisionPaths, qualityAnchors, governing)
		if because.isEmpty() {
			continue
		}
		selected = append(selected, candidate{sandbox: sandbox, because: because})
	}
	sort.Slice(selected, func(i, j int) bool { return selected[i].sandbox.ID < selected[j].sandbox.ID })

	ok := true
	entries := make([]SandboxRunEntry, 0, len(selected))
	for _, item := range selected {
		steps, _, cycleOK := sandboxCycle(deps, repo, item.sandbox, true)
		if !cycleOK {
			ok = false
		}
		entries = append(entries, SandboxRunEntry{ID: item.sandbox.ID, Because: item.because, Steps: steps})
	}
	return SandboxRunResult{Files: &SandboxRunFilesOutput{Files: owners, Sandboxes: entries}, OK: ok}, nil, nil
}
