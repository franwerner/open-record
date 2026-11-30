package store

import (
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
)

// EntryKind tells a caller what to do with an entry. It is load-bearing: at a
// concern level the answer is mixed, and without it a reader cannot tell what it
// descends into from what it opens.
type EntryKind string

const (
	// EntryGroup is a level: descend.
	EntryGroup EntryKind = "group"
	// EntryRecord is a file: open.
	EntryRecord EntryKind = "record"
)

// Entry is one child of a level, carrying only what is needed to decide whether
// to go further — never the body.
type Entry struct {
	Kind        EntryKind `json:"kind"`
	Path        string    `json:"path"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      Status    `json:"status,omitempty"`
	Components  []string  `json:"components,omitempty"`
}

// specTypeSummary is what each of the five types is, shipped with the binary
// for the same reason storeSummary is: the types are the format, not a
// project's choice. Without this a project has to invent wording for a thing the
// binary already defines, and every project invents different wording for the
// same five types — in the one place the format most wants a shared vocabulary,
// since these descriptions are what an agent reads to decide where to descend.
var specTypeSummary = map[string]Entry{
	"flow": {
		Title:       "Flow",
		Description: "An operation facing an actor: someone does something and the system responds. Descend here for the steps of an operation, where it forks, and what an actor is told when it fails.",
	},
	"rule": {
		Title:       "Rule",
		Description: "A cross-cutting invariant with no flow of its own. Descend here for a limit or a guarantee that holds across several operations rather than inside one.",
	},
	"lifecycle": {
		Title:       "Lifecycle",
		Description: "An entity's state machine: which states exist and what moves between them. Descend here to find out whether something can still be changed, cancelled or undone.",
	},
	"process": {
		Title:       "Process",
		Description: "Work triggered by an event rather than by an actor. Descend here for what happens on its own — a webhook arriving, a schedule firing — and what it does when it happens twice.",
	},
	"quality": {
		Title:       "Quality",
		Description: "A quality attribute of a behaviour the system already has: a percentile, a load or a measurement window, never a plain yes or no. Descend here for a performance, availability or similar target, and what qualifies it.",
	},
}

// SpecTypeSummary returns the shipped title and description for a spec type.
func SpecTypeSummary(name string) (Entry, bool) {
	summary, known := specTypeSummary[name]
	return summary, known
}

// Declared reports whether the store knows a coordinate even with nothing on
// disk for it.
//
// The stores themselves, the declared components and the five spec types all
// exist by declaration. "Nothing has been filed here yet" and "there is no such
// place" are different answers, and only the second is a bad coordinate — which
// is what lets a listing advertise a level a reader can then actually open.
func Declared(repo string, coordinate Coordinate) bool {
	switch {
	case coordinate.IsRoot(), coordinate.Depth() == 0:
		return true
	case coordinate.Kind == Specs && coordinate.Depth() == 1:
		return isSpecType(coordinate.Segments[0])
	case coordinate.Kind == Decisions && coordinate.Depth() == 1:
		set, err := LoadComponents(repo)
		return err == nil && set.Has(coordinate.Segments[0])
	default:
		return false
	}
}

// File is one record found by a walk, with the coordinate context a caller needs
// to read it correctly.
type File struct {
	// Path is store-relative, so it doubles as a coordinate.
	Path string
	Kind Kind
	// IsIndex separates a level's index from a record. Both are searched, but
	// an index hit means *descend here* and a record hit means *open this*.
	IsIndex bool
}

// Walk visits every markdown file under a coordinate, indexes included.
func Walk(repo string, coordinate Coordinate) ([]File, []finding.Finding, error) {
	var (
		files    []File
		findings []finding.Finding
	)
	roots := []Coordinate{coordinate}
	if coordinate.IsRoot() {
		roots = nil
		for _, kind := range Kinds {
			roots = append(roots, Coordinate{Kind: kind})
		}
	}
	for _, root := range roots {
		dir := root.Dir(repo)
		if _, err := os.Stat(dir); err != nil {
			// A declared level with nothing filed in it is empty, not wrong. A
			// coordinate nobody declared and nothing created is wrong, and
			// skipping it silently is what let `validate` report a clean store
			// for a component somebody had renamed.
			if Declared(repo, root) {
				continue
			}
			return nil, nil, finding.Errorf(finding.CodeInvalidCoordinate,
				"%s does not exist", root).At(root.String())
		}
		err := filepath.WalkDir(dir, func(full string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			relative, relErr := filepath.Rel(dir, full)
			if relErr != nil {
				return nil //nolint:nilerr // a path that cannot be made relative is skipped
			}
			slashed := filepath.ToSlash(relative)
			depth := 0
			if slashed != "." {
				depth = strings.Count(slashed, "/") + 1
			}
			if entry.IsDir() {
				if root.Depth()+depth > MaxSegments(root.Kind) {
					findings = append(findings, finding.Errorf(finding.CodeUnexpectedNesting,
						"a subgroup is one level and never nested; nothing below this is read").At(path.Join(root.String(), slashed)))
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(entry.Name(), ".md") {
				return nil
			}
			files = append(files, File{
				Path:    path.Join(root.String(), slashed),
				Kind:    root.Kind,
				IsIndex: entry.Name() == IndexFile,
			})
			return nil
		})
		if err != nil {
			return nil, nil, finding.Errorf(finding.CodeInvalidCoordinate, "walk %s: %v", root, err).At(root.String())
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, findings, nil
}
