package governance

import (
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/franwerner/open-record/internal/check"
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// FilesGovernance is `impact --files`'s own resolution, file → components →
// records, factored out so `check run --files`/`sandbox run --files` (task
// 13b) select against the identical chain rather than a parallel resolver:
// every declared component containing each file, every decision filed
// under one of those components, and every spec naming one of them plus,
// one hop further, every quality spec that qualifies a spec already
// included. Called only after a caller has already validated the whole
// store with no error, exactly like ImpactFiles itself does.
func FilesGovernance(git Git, repo string, files []string) (map[string][]string, map[string][]FileDecisionRef, []FileSpecRef, error) {
	declared, err := store.LoadComponents(repo)
	if err != nil {
		return nil, nil, nil, err
	}
	coverage, _, err := check.ComputeCoverage(repo, git)
	if err != nil {
		return nil, nil, nil, err
	}

	fileOwners := map[string][]string{}
	components := map[string]bool{}
	for _, raw := range files {
		normalised := store.NormalisePath(raw)
		owners := declared.OwnersOf(normalised)
		if owners == nil {
			owners = []string{}
		}
		fileOwners[normalised] = owners
		for _, id := range owners {
			components[id] = true
		}
	}

	decisions, err := buildFileDecisions(repo, coverage, components)
	if err != nil {
		return nil, nil, nil, err
	}
	specs, err := buildFileSpecs(repo, coverage, components)
	if err != nil {
		return nil, nil, nil, err
	}
	return fileOwners, decisions, specs, nil
}

// buildFileDecisions lists every decision filed under one of components,
// keyed by component id — a decision belongs to exactly one, the folder it
// is filed under, so there is nothing to deduplicate across keys.
func buildFileDecisions(repo string, coverage check.Coverage, components map[string]bool) (map[string][]FileDecisionRef, error) {
	result := map[string][]FileDecisionRef{}
	for id := range components {
		files, _, err := store.Walk(repo, store.Coordinate{Kind: store.Decisions, Segments: []string{id}})
		if err != nil {
			return nil, err
		}
		items := make([]FileDecisionRef, 0, len(files))
		for _, file := range files {
			if file.IsIndex {
				continue
			}
			full := filepath.Join(repo, store.Root, filepath.FromSlash(file.Path))
			record, findings := store.ReadRecord(full, store.Decisions)
			if finding.HasError(findings) {
				continue
			}
			items = append(items, FileDecisionRef{
				Path: file.Path, Status: string(record.Status), Description: record.Description,
				VerifiedBy: VerifiedBy(repo, file.Path), AnnotatedIn: buildAnnotatedIn(coverage, file.Path),
			})
		}
		sort.Slice(items, func(i, j int) bool { return items[i].Path < items[j].Path })
		result[id] = items
	}
	return result, nil
}

// specCandidate is one spec read once while building files mode's `specs`,
// kept so a second pass (quality specs qualifying an already-included
// spec) never re-reads the store.
type specCandidate struct {
	path     string
	specType string
	record   store.Record
}

// buildFileSpecs lists every spec naming at least one of components, plus
// every quality spec whose `qualifies` names a spec already included that
// way — one hop, even when that quality spec itself names none of
// components. Each spec appears once, sorted by path, with its own
// `components`.
func buildFileSpecs(repo string, coverage check.Coverage, components map[string]bool) ([]FileSpecRef, error) {
	files, _, err := store.Walk(repo, store.Coordinate{Kind: store.Specs})
	if err != nil {
		return nil, err
	}

	all := map[string]specCandidate{}
	for _, file := range files {
		if file.IsIndex {
			continue
		}
		full := filepath.Join(repo, store.Root, filepath.FromSlash(file.Path))
		record, findings := store.ReadRecord(full, store.Specs)
		if finding.HasError(findings) {
			continue
		}
		coordinate, err := store.ParseCoordinate(path.Dir(file.Path))
		if err != nil {
			continue
		}
		specType := ""
		if coordinate.Depth() > 0 {
			specType = coordinate.Segments[0]
		}
		all[file.Path] = specCandidate{path: file.Path, specType: specType, record: record}
	}

	included := map[string]bool{}
	for candidatePath, candidate := range all {
		if namesAny(candidate.record.Components, components) {
			included[candidatePath] = true
		}
	}
	for candidatePath, candidate := range all {
		if included[candidatePath] || candidate.specType != "quality" {
			continue
		}
		for _, ref := range candidate.record.Qualifies {
			target, _, _ := strings.Cut(ref, "#")
			resolved, ok := check.ResolveRecordRef(target)
			if ok && included[resolved] {
				included[candidatePath] = true
				break
			}
		}
	}

	result := make([]FileSpecRef, 0, len(included))
	for candidatePath := range included {
		candidate := all[candidatePath]
		entry := FileSpecRef{
			Path: candidate.path, Status: string(candidate.record.Status), Description: candidate.record.Description,
			Components:  sortedCopy(candidate.record.Components),
			VerifiedBy:  VerifiedBy(repo, candidate.path),
			AnnotatedIn: buildAnnotatedIn(coverage, candidate.path),
		}
		anchors := check.Anchors(candidate.record.Body)
		entry.Scenarios = Scenarios(coverage, candidate.path, anchors)

		if candidate.specType == "quality" {
			entry.Qualifies = append([]string{}, candidate.record.Qualifies...)
			verification, err := buildVerification(repo, candidate.path, candidate.record.Body)
			if err != nil {
				return nil, err
			}
			entry.Verification = verification
		}
		result = append(result, entry)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Path < result[j].Path })
	return result, nil
}

// namesAny reports whether any of recordComponents names a component in
// wanted, comparing case-insensitively the same way check.Record's own
// component validation does.
func namesAny(recordComponents []string, wanted map[string]bool) bool {
	for _, named := range recordComponents {
		for id := range wanted {
			if strings.EqualFold(named, id) {
				return true
			}
		}
	}
	return false
}

// sortedCopy returns values sorted, never mutating the slice a caller
// still holds a reference to, and never nil — an empty input becomes an
// empty slice, so the field it fills is always a JSON array, never null.
func sortedCopy(values []string) []string {
	out := append([]string{}, values...)
	sort.Strings(out)
	return out
}
