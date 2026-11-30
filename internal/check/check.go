package check

import (
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/franwerner/open-record/internal/annotation"
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// FlatConcern is how many loose records in one concern earn a suggestion to
// group them. It is the floor for noticing, never a trigger: what belongs
// together is a judgement about the records, not about how many there are.
const FlatConcern = 5

// Record checks one record whole — frontmatter and body — plus, for a
// `quality` spec, its `qualifies` link against whatever else is already on
// disk. repo is needed only for that last part: every other check here looks
// at nothing but raw.
func Record(raw []byte, coordinate store.Coordinate, declared store.Components, actors store.Actors, repo, path string) []finding.Finding {
	record, findings := store.ParseRecord(raw, coordinate.Kind, path)

	if record.BodyHash != "" && store.BodyHash(record.Body) != record.BodyHash {
		// A malformed or absent value was already reported by ParseRecord; this
		// only fires when there was something well-formed to disagree with.
		findings = append(findings, finding.Errorf(finding.CodeBodyHashMismatch,
			"the body no longer matches its stamped hash — it was changed outside record write/edit").At(path))
	}

	if coordinate.Kind == store.Specs {
		for _, component := range record.Components {
			if !declared.Has(component) {
				// A typo here never fails on its own — it just stops matching,
				// forever.
				findings = append(findings, finding.Errorf(finding.CodeUndeclaredComponent,
					"%q is not declared in %s", component, store.ComponentsFile).At(path))
			}
		}
	}

	specType := ""
	if coordinate.Kind == store.Specs && coordinate.Depth() > 0 {
		specType = coordinate.Segments[0]
	}
	findings = append(findings, Body(record.Body, coordinate.Kind, specType, path, repo)...)
	findings = append(findings, checkQualifies(record, coordinate, repo, path)...)
	findings = append(findings, checkServes(record, coordinate, repo, path)...)
	findings = append(findings, checkDependsOn(record, coordinate, repo, path)...)
	findings = append(findings, checkInitiatedBy(record, coordinate, actors, path)...)
	findings = append(findings, checkActorMentions(record, actors, path)...)
	return findings
}

// Store checks everything under a coordinate, recursively.
func Store(repo string, coordinate store.Coordinate, git annotation.Git) ([]finding.Finding, error) {
	var findings []finding.Finding

	declared, err := store.LoadComponents(repo)
	if err != nil {
		if item, ok := err.(finding.Finding); ok {
			findings = append(findings, item)
		} else {
			return nil, err
		}
	} else {
		findings = append(findings, declared.Validate(repo)...)
		findings = append(findings, orphanComponentFolders(repo, declared)...)
		// Whether the file itself can be trusted is a question of its own,
		// independent of whether what it declares is well-formed: a
		// components.json edited by hand to add a path can still be
		// perfectly valid shape-wise.
		findings = append(findings, store.VerifyComponents(repo, declared)...)
	}

	actors, err := store.LoadActors(repo)
	if err != nil {
		if !store.IsActorsUndeclared(err) {
			if item, ok := err.(finding.Finding); ok {
				findings = append(findings, item)
			} else {
				return nil, err
			}
		}
		// An undeclared actors.json is benign on its own — see LoadActors —
		// so nothing is reported here; a spec or decision that actually
		// needs an actor reports its own finding below, through Record.
	} else {
		findings = append(findings, actors.Validate()...)
		findings = append(findings, store.VerifyActors(repo, actors)...)
	}

	checks, err := store.LoadChecks(repo)
	if err != nil {
		if !store.IsChecksUndeclared(err) {
			if item, ok := err.(finding.Finding); ok {
				findings = append(findings, item)
			} else {
				return nil, err
			}
		}
		// An undeclared checks.json is benign on its own, the same as
		// actors.json above — nothing requires a check to exist.
	} else {
		findings = append(findings, checks.Validate()...)
		findings = append(findings, store.VerifyChecks(repo, checks)...)
		for _, item := range checks.Checks {
			findings = append(findings, CheckEntry(repo, item, store.ChecksFile)...)
		}
	}

	workspace, err := store.LoadWorkspace(repo)
	if err != nil {
		if !store.IsWorkspaceUndeclared(err) {
			if item, ok := err.(finding.Finding); ok {
				findings = append(findings, item)
			} else {
				return nil, err
			}
		}
	} else {
		findings = append(findings, workspace.Validate()...)
		findings = append(findings, store.VerifyWorkspace(repo, workspace)...)
	}

	sandboxes, err := store.LoadSandboxes(repo)
	if err != nil {
		if !store.IsSandboxesUndeclared(err) {
			if item, ok := err.(finding.Finding); ok {
				findings = append(findings, item)
			} else {
				return nil, err
			}
		}
		// An undeclared sandbox.json is benign on its own, the same as
		// actors.json and checks.json above — nothing requires a sandbox
		// to exist.
	} else {
		findings = append(findings, sandboxes.Validate()...)
		findings = append(findings, store.VerifySandboxes(repo, sandboxes)...)
		for _, item := range sandboxes.Sandboxes {
			findings = append(findings, SandboxEntry(repo, item, store.SandboxFile)...)
		}
	}

	// Task 14's registry: one JSON file per record under ComplianceDir,
	// never a single declaration like checks.json/sandbox.json above, so
	// there is nothing to load before the walk — ComplianceStore walks
	// whatever is already on disk and reports its own findings directly.
	complianceFindings, err := ComplianceStore(repo)
	if err != nil {
		return nil, err
	}
	findings = append(findings, complianceFindings...)

	files, walkFindings, err := store.Walk(repo, coordinate)
	if err != nil {
		return nil, err
	}
	findings = append(findings, walkFindings...)

	for _, file := range files {
		full := filepath.Join(repo, store.Root, filepath.FromSlash(file.Path))
		if file.IsIndex {
			_, indexFindings := store.ReadIndex(full)
			findings = append(findings, indexFindings...)
			continue
		}
		raw, readErr := os.ReadFile(full)
		if readErr != nil {
			findings = append(findings, finding.Errorf(finding.CodeInvalidFrontmatter,
				"cannot read the record: %v", readErr).At(file.Path))
			continue
		}
		recordCoordinate, parseErr := store.ParseCoordinate(path.Dir(file.Path))
		if parseErr != nil {
			findings = append(findings, finding.Errorf(finding.CodeInvalidCoordinate, "%v", parseErr).At(file.Path))
			continue
		}
		findings = append(findings, Record(raw, recordCoordinate, declared, actors, repo, file.Path)...)
	}

	findings = append(findings, flatConcerns(files)...)

	annotationFindings, err := CheckAnnotations(repo, coordinate, git)
	if err != nil {
		return nil, err
	}
	findings = append(findings, annotationFindings...)

	return Sorted(findings), nil
}

// orphanComponentFolders reports a folder under decisions/ that no declaration
// covers. Its records would govern nothing, because nothing resolves to it.
func orphanComponentFolders(repo string, declared store.Components) []finding.Finding {
	dir := store.Coordinate{Kind: store.Decisions}.Dir(repo)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var findings []finding.Finding
	for _, entry := range entries {
		if !entry.IsDir() || declared.Has(entry.Name()) {
			continue
		}
		findings = append(findings, finding.Errorf(finding.CodeOrphanComponent,
			"%q is not declared in %s, so nothing resolves to it and its records govern nothing", entry.Name(), store.ComponentsFile).
			At(path.Join(string(store.Decisions), entry.Name())))
	}
	return findings
}

// flatConcerns is maintenance, not correctness: a level holding many loose
// records has an index that lists rather than orients.
func flatConcerns(files []store.File) []finding.Finding {
	loose := map[string]int{}
	for _, file := range files {
		if file.IsIndex {
			continue
		}
		loose[path.Dir(file.Path)]++
	}
	var findings []finding.Finding
	for _, parent := range sortedCounts(loose) {
		if loose[parent] < FlatConcern {
			continue
		}
		findings = append(findings, finding.Warnf(finding.CodeConcernTooFlat,
			"%d records sit loose here; if some share a theme, a subgroup gives a reader context a long list cannot", loose[parent]).At(parent))
	}
	return findings
}

func sortedCounts(counts map[string]int) []string {
	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// Sorted puts findings in a stable order — by path, then code — so two runs over
// the same store produce identical output and a CI diff means something.
func Sorted(findings []finding.Finding) []finding.Finding {
	sort.SliceStable(findings, func(i, j int) bool {
		if findings[i].Path != findings[j].Path {
			return findings[i].Path < findings[j].Path
		}
		if findings[i].Code != findings[j].Code {
			return findings[i].Code < findings[j].Code
		}
		return strings.Compare(findings[i].Message, findings[j].Message) < 0
	})
	return findings
}
