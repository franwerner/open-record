package governance

import (
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// storeSummary is what the root level says about each store. It is fixed text
// rather than a file, because the two stores are the format, not a project's
// choice.
var storeSummary = map[store.Kind]store.Entry{
	store.Decisions: {
		Title:       "Decisions",
		Description: "What was chosen and why, filed by the component it governs. Descend here to find what constrains the code you are about to change.",
	},
	store.Specs: {
		Title:       "Specs",
		Description: "What the system does, by kind of behaviour. Descend here to find the contract a user would notice.",
	},
}

// Map is `map`: it lists what hangs off a coordinate.
//
// Two levels are not read off the disk. The components and the five spec types
// come from what is *declared*, so a surface with no records still appears:
// "this has nothing yet" and "this does not exist" are different answers and
// only one of them is true.
func Map(repo string, coordinate store.Coordinate) ([]store.Entry, []finding.Finding, error) {
	switch {
	case coordinate.IsRoot():
		return rootLevel(), nil, nil
	case coordinate.Depth() == 0 && coordinate.Kind == store.Decisions:
		return componentLevel(repo)
	case coordinate.Depth() == 0 && coordinate.Kind == store.Specs:
		return specTypeLevel(repo)
	default:
		return diskLevel(repo, coordinate)
	}
}

// LookupCoordinate is the --for rule the two content-lookup commands share.
// grep and search go and read records, and a record is read in one component
// or not at all — so a bare `decisions` is refused here rather than answered
// across every component at once.
//
// It is deliberately not in store.ParseCoordinate: map and validate reach the
// decisions root on purpose, and this is command policy, not coordinate syntax.
func LookupCoordinate(command, raw string) (store.Coordinate, error) {
	if strings.TrimSpace(raw) == "" {
		return store.Coordinate{}, finding.Errorf(finding.CodeUsage,
			"%s needs --for: there is no unscoped search", command)
	}
	coordinate, err := store.ParseCoordinate(raw)
	if err != nil {
		return store.Coordinate{}, err
	}
	if coordinate.Kind == store.Decisions && coordinate.Depth() == 0 {
		return store.Coordinate{}, finding.Errorf(finding.CodeUsage,
			"a decision governs one component, so %s needs one: --for decisions/<component>; `openrecord map --for decisions` lists them",
			command)
	}
	return coordinate, nil
}

func rootLevel() []store.Entry {
	entries := make([]store.Entry, 0, len(store.Kinds))
	for _, kind := range store.Kinds {
		entry := storeSummary[kind]
		entry.Kind = store.EntryGroup
		entry.Path = string(kind)
		entries = append(entries, entry)
	}
	return entries
}

func componentLevel(repo string) ([]store.Entry, []finding.Finding, error) {
	set, err := store.LoadComponents(repo)
	if err != nil {
		return nil, nil, err
	}
	var (
		entries  []store.Entry
		findings []finding.Finding
	)
	for _, id := range set.IDs() {
		coordinate := store.Coordinate{Kind: store.Decisions, Segments: []string{id}}
		entry, entryFindings := groupEntry(repo, coordinate)
		entries = append(entries, entry)
		findings = append(findings, entryFindings...)
	}
	return entries, findings, nil
}

func specTypeLevel(repo string) ([]store.Entry, []finding.Finding, error) {
	var (
		entries  []store.Entry
		findings []finding.Finding
	)
	for _, specType := range store.SpecTypes {
		coordinate := store.Coordinate{Kind: store.Specs, Segments: []string{specType}}
		entry, entryFindings := groupEntry(repo, coordinate)
		entries = append(entries, entry)
		findings = append(findings, entryFindings...)
	}
	return entries, findings, nil
}

// groupEntry describes a declared level, whether or not it exists on disk. A
// level that has not been created yet is listed with no description rather than
// hidden, so a reader sees the surface exists and nothing has been filed in it.
func groupEntry(repo string, coordinate store.Coordinate) (store.Entry, []finding.Finding) {
	entry := store.Entry{
		Kind:  store.EntryGroup,
		Path:  coordinate.String(),
		Title: coordinate.Segments[len(coordinate.Segments)-1],
	}
	if coordinate.Kind == store.Specs && coordinate.Depth() == 1 {
		if shipped, known := store.SpecTypeSummary(coordinate.Segments[0]); known {
			entry.Title, entry.Description = shipped.Title, shipped.Description
		}
	}
	indexPath := filepath.Join(coordinate.Dir(repo), store.IndexFile)
	if _, err := os.Stat(indexPath); err != nil {
		return entry, nil
	}
	index, findings := store.ReadIndex(indexPath)
	if index.Title != "" {
		entry.Title = index.Title
	}
	// Only when it says something: a project's index overrides the shipped
	// wording, an unwritten one does not replace it with nothing.
	if index.Description != "" {
		entry.Description = index.Description
	}
	return entry, findings
}

func diskLevel(repo string, coordinate store.Coordinate) ([]store.Entry, []finding.Finding, error) {
	dir := coordinate.Dir(repo)
	children, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			if store.Declared(repo, coordinate) {
				// Declared, with nothing filed in it yet. An empty listing is the
				// true answer, and it is what keeps every group a listing
				// advertises openable.
				return []store.Entry{}, nil, nil
			}
			// A search hands back record paths, so feeding one straight back in
			// is the likeliest mistake there is. Reporting that the path with its
			// extension stripped does not exist points at a level nobody wrote,
			// rather than at the file sitting right there.
			if _, err := os.Stat(dir + ".md"); err == nil {
				parent := store.Coordinate{Kind: coordinate.Kind, Segments: coordinate.Segments[:coordinate.Depth()-1]}
				return nil, nil, finding.Errorf(finding.CodeInvalidCoordinate,
					"%s.md is a record — open it. The level holding it is %s",
					coordinate, parent).At(coordinate.String() + ".md")
			}
			return nil, nil, finding.Errorf(finding.CodeInvalidCoordinate,
				"%s does not exist", coordinate).At(coordinate.String())
		}
		return nil, nil, finding.Errorf(finding.CodeInvalidCoordinate, "read %s: %v", coordinate, err).At(coordinate.String())
	}

	var (
		entries  []store.Entry
		findings []finding.Finding
	)
	for _, child := range children {
		childPath := path.Join(coordinate.String(), child.Name())
		if child.IsDir() {
			if coordinate.Depth() >= store.MaxSegments(coordinate.Kind) {
				findings = append(findings, finding.Errorf(finding.CodeUnexpectedNesting,
					"a subgroup is one level and never nested; nothing below %s is read", coordinate).At(childPath))
				continue
			}
			entry, entryFindings := groupEntry(repo, coordinate.Child(child.Name()))
			entries = append(entries, entry)
			findings = append(findings, entryFindings...)
			continue
		}
		if !isRecordFile(child.Name()) {
			continue
		}
		record, recordFindings := store.ReadRecord(filepath.Join(dir, child.Name()), coordinate.Kind)
		findings = append(findings, recordFindings...)
		entries = append(entries, store.Entry{
			Kind:        store.EntryRecord,
			Path:        childPath,
			Title:       record.Title,
			Description: record.Description,
			Status:      record.Status,
			Components:  record.Components,
		})
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Kind != entries[j].Kind {
			return entries[i].Kind == store.EntryGroup
		}
		return entries[i].Path < entries[j].Path
	})
	return entries, findings, nil
}

func isRecordFile(name string) bool {
	return name != store.IndexFile && strings.HasSuffix(name, ".md")
}
