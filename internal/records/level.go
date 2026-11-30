package records

import (
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/franwerner/open-record/internal/catalogue"
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// LevelAdded is what `level add` reports: the level created, its index, and
// where its prose came from — "given", "shipped" (a spec type) or
// "catalogue" (a concern).
type LevelAdded struct {
	Coordinate string
	Index      store.Index
	Source     string
}

// AddLevel creates the level at raw with its INDEX.md, defaulting a blank
// title or description from what the binary ships for that level's name.
func AddLevel(repo, raw, title, description string) (LevelAdded, error) {
	coordinate, err := store.ParseCoordinate(raw)
	if err != nil {
		return LevelAdded{}, err
	}
	if coordinate.Depth() == 0 {
		return LevelAdded{}, finding.Errorf(finding.CodeUsage,
			"%q names a store, not a level: a component is declared with `component add`, and a spec type always exists", raw)
	}
	if coordinate.Kind == store.Decisions && coordinate.Depth() == 1 {
		return LevelAdded{}, finding.Errorf(finding.CodeUsage,
			"%q is a component: declare it with `component add`, which also records the paths it owns", raw)
	}

	if err := parentExists(repo, coordinate); err != nil {
		return LevelAdded{}, err
	}
	if _, statErr := os.Stat(filepath.Join(coordinate.Dir(repo), store.IndexFile)); statErr == nil {
		return LevelAdded{}, finding.Errorf(finding.CodeUsage, "%s already exists", path.Join(coordinate.String(), store.IndexFile))
	}

	name := coordinate.Segments[coordinate.Depth()-1]
	index := store.Index{Title: title, Description: description}
	source := "given"
	// A spec type is defined by the binary, so it has an answer here. A concern
	// comes from the catalogue. A subgroup has neither, by design.
	if shipped, known := shippedLevel(coordinate); known {
		source = shipped.source
		if index.Title == "" {
			index.Title = shipped.title
		}
		if index.Description == "" {
			index.Description = shipped.description
		}
	}
	if strings.TrimSpace(index.Title) == "" || strings.TrimSpace(index.Description) == "" {
		if coordinate.Depth() == store.MaxSegments(coordinate.Kind) {
			// The one level with no default anywhere: what a cluster of records
			// shares is a judgement about those records, so pointing at a list
			// of concerns here would be answering a question nobody asked.
			return LevelAdded{}, finding.Errorf(finding.CodeUsage,
				"a subgroup is named for whatever its records share, so %q needs --title and --description", name)
		}
		return LevelAdded{}, finding.Errorf(finding.CodeUsage,
			"%q is not in the catalogue, so level add needs --title and --description; the catalogue has %s",
			name, strings.Join(catalogue.IDs(), ", "))
	}

	if err := writeIndex(repo, coordinate, index); err != nil {
		return LevelAdded{}, err
	}
	return LevelAdded{Coordinate: coordinate.String(), Index: index, Source: source}, nil
}

// shippedLevel is what the binary already knows about a level's name, and where
// it knows it from. Reported as `source` so a caller can tell prose it supplied
// from prose it was given.
func shippedLevel(coordinate store.Coordinate) (struct{ title, description, source string }, bool) {
	var shipped struct{ title, description, source string }
	name := coordinate.Segments[coordinate.Depth()-1]

	if coordinate.Kind == store.Specs && coordinate.Depth() == 1 {
		summary, known := store.SpecTypeSummary(name)
		if !known {
			return shipped, false
		}
		shipped.title, shipped.description, shipped.source = summary.Title, summary.Description, "shipped"
		return shipped, true
	}
	if coordinate.Kind == store.Decisions && coordinate.Depth() == 2 {
		concern, known := catalogue.Lookup(name)
		if !known {
			return shipped, false
		}
		shipped.title, shipped.description, shipped.source = concern.Title(), concern.Description, "catalogue"
		return shipped, true
	}
	return shipped, false
}

// parentExists refuses to create a level whose parent is not there. Under
// decisions the parent of a concern is a component, and that must be declared
// rather than conjured — an undeclared folder resolves to nothing.
func parentExists(repo string, coordinate store.Coordinate) error {
	parent := store.Coordinate{Kind: coordinate.Kind, Segments: coordinate.Segments[:coordinate.Depth()-1]}

	if coordinate.Kind == store.Decisions && parent.Depth() == 1 {
		declared, err := store.LoadComponents(repo)
		if err != nil {
			return err
		}
		if !declared.Has(parent.Segments[0]) {
			return finding.Errorf(finding.CodeOrphanComponent,
				"%q is not a declared component; declare it with `component add` first", parent.Segments[0])
		}
		return nil
	}
	if parent.Depth() == 0 {
		return nil
	}
	if info, err := os.Stat(parent.Dir(repo)); err != nil || !info.IsDir() {
		return finding.Errorf(finding.CodeUsage, "%s does not exist; create it before its subgroup", parent)
	}
	return nil
}
