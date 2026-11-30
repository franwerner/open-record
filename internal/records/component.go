package records

import (
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// ComponentAdded is what `component add` reports: the id declared, the paths
// it owns, and the index written for it.
type ComponentAdded struct {
	ID    string
	Paths []string
	Index string
}

// AddComponent declares surface id owning paths, and writes its
// decisions/<id>/INDEX.md with title and description.
func AddComponent(repo, id string, paths []string, title, description string) (ComponentAdded, error) {
	if len(paths) == 0 {
		return ComponentAdded{}, finding.Errorf(finding.CodeUsage, "component add needs at least one --path: a surface owning nothing can never be resolved from a file")
	}
	// The description is what tells a later reader when to descend into this
	// component, and it is prose no binary can invent — the same reason the
	// declaration itself is required.
	if strings.TrimSpace(title) == "" || strings.TrimSpace(description) == "" {
		return ComponentAdded{}, finding.Errorf(finding.CodeUsage, "component add needs --title and --description: a surface nobody described does not navigate")
	}

	set, err := store.LoadComponents(repo)
	if err != nil && !store.IsUndeclared(err) {
		return ComponentAdded{}, err
	}
	// A components.json that exists is checked before anything else touches
	// it: writing over a file edited outside the tool would launder the
	// edit into a hash that now matches again, which is the one thing this
	// mechanism exists to prevent. A genuinely undeclared store has no file
	// yet, so there is nothing to have tampered with.
	if err == nil {
		if findings := store.VerifyComponents(repo, set); len(findings) > 0 {
			return ComponentAdded{}, findings[0]
		}
	}
	if set.Has(id) {
		return ComponentAdded{}, finding.Errorf(finding.CodeUsage, "%q is already declared; edit %s or remove it first", id, store.ComponentsFile)
	}
	set.Components = append(set.Components, store.Component{ID: id, Paths: paths})

	coordinate := store.Coordinate{Kind: store.Decisions, Segments: []string{id}}
	if err := writeIndex(repo, coordinate, store.Index{Title: title, Description: description}); err != nil {
		return ComponentAdded{}, err
	}
	if err := set.Save(repo); err != nil {
		return ComponentAdded{}, finding.Errorf(finding.CodeUsage, "write %s: %v", store.ComponentsFile, err)
	}
	return ComponentAdded{ID: id, Paths: paths, Index: path.Join(coordinate.String(), store.IndexFile)}, nil
}

// EditComponent replaces the title and the description of declared surface
// id that are not blank, and returns its index as it now reads.
func EditComponent(repo, id, title, description string) (store.Index, error) {
	set, err := store.LoadComponents(repo)
	if err != nil {
		return store.Index{}, err
	}
	// Same principle as add and remove: a components.json that cannot be
	// trusted is never written over, so a hand-edit is never laundered into a
	// hash that matches again.
	if findings := store.VerifyComponents(repo, set); len(findings) > 0 {
		return store.Index{}, findings[0]
	}
	if !set.Has(id) {
		return store.Index{}, finding.Errorf(finding.CodeUsage, "%q is not declared", id)
	}

	// Title and description live in decisions/<id>/INDEX.md, not in
	// components.json — the same one-home-per-fact split `component add`
	// writes under. There is no --path here: moving what directories a
	// component owns is a different, riskier operation (it can orphan files
	// `component remove` already refuses to orphan) and is not this command's
	// job.
	coordinate := store.Coordinate{Kind: store.Decisions, Segments: []string{id}}
	indexPath := filepath.Join(coordinate.Dir(repo), store.IndexFile)
	current, findings := store.ReadIndex(indexPath)
	if len(findings) > 0 {
		return store.Index{}, findings[0]
	}

	if strings.TrimSpace(title) != "" {
		current.Title = title
	}
	if strings.TrimSpace(description) != "" {
		current.Description = description
	}

	if err := os.WriteFile(indexPath, store.RenderIndex(current), 0o644); err != nil {
		return store.Index{}, finding.Errorf(finding.CodeUsage, "write %s: %v", path.Join(coordinate.String(), store.IndexFile), err)
	}
	return current, nil
}

// RemoveComponent undeclares surface id and deletes its decisions/<id>/
// folder, refusing while anything still references it.
func RemoveComponent(repo, id string) error {
	set, err := store.LoadComponents(repo)
	if err != nil {
		return err
	}
	if findings := store.VerifyComponents(repo, set); len(findings) > 0 {
		return findings[0]
	}
	if !set.Has(id) {
		return finding.Errorf(finding.CodeUsage, "%q is not declared", id)
	}

	// Deleting records as a side effect of a configuration change is the worst
	// thing this command could do, so both kinds of reference block it.
	held, err := referencesTo(repo, id)
	if err != nil {
		return err
	}
	if len(held) > 0 {
		return finding.Errorf(finding.CodeUsage,
			"%q is still referenced by %d file(s) and was not removed: %s", id, len(held), strings.Join(held, ", "))
	}

	kept := make([]store.Component, 0, len(set.Components))
	for _, component := range set.Components {
		if !strings.EqualFold(component.ID, id) {
			kept = append(kept, component)
		}
	}
	set.Components = kept
	if err := set.Save(repo); err != nil {
		return finding.Errorf(finding.CodeUsage, "write %s: %v", store.ComponentsFile, err)
	}
	coordinate := store.Coordinate{Kind: store.Decisions, Segments: []string{id}}
	if err := os.RemoveAll(coordinate.Dir(repo)); err != nil {
		return finding.Errorf(finding.CodeUsage, "remove %s: %v", coordinate, err)
	}
	return nil
}

// referencesTo finds everything that would be orphaned by removing a component:
// records filed under it, and specs naming it.
func referencesTo(repo, id string) ([]string, error) {
	var held []string

	files, _, err := store.Walk(repo, store.Coordinate{Kind: store.Decisions, Segments: []string{id}})
	if err == nil {
		for _, file := range files {
			if !file.IsIndex {
				held = append(held, file.Path)
			}
		}
	}

	specs, _, err := store.Walk(repo, store.Coordinate{Kind: store.Specs})
	if err != nil {
		return nil, err
	}
	for _, file := range specs {
		if file.IsIndex {
			continue
		}
		record, _ := store.ReadRecord(filepath.Join(repo, store.Root, filepath.FromSlash(file.Path)), store.Specs)
		for _, component := range record.Components {
			if strings.EqualFold(component, id) {
				held = append(held, file.Path)
				break
			}
		}
	}
	return held, nil
}

// Owners is what `component owners` reports about a repository path. Found
// is false when no declared surface owns it; Declared then lists them all.
type Owners struct {
	Found    bool
	Owner    string
	Map      string
	Specs    []string
	Declared []string
}

// ComponentOwners resolves which declared surface owns target, and the specs
// naming that surface.
func ComponentOwners(repo, target string) (Owners, error) {
	set, err := store.LoadComponents(repo)
	if err != nil {
		return Owners{}, err
	}
	owner, found := set.OwnerOf(target)
	if !found {
		// Reported rather than defaulted: a path outside every declared surface
		// is exactly what a scope check needs to see. And no specs: they are
		// found through the owner, and there is no owner.
		return Owners{Declared: set.IDs(), Specs: []string{}}, nil
	}

	// Both halves of "what governs this file". A decision is closed inside one
	// surface, so it resolves from the path; a capability crosses surfaces and
	// names them instead, which is why it needs looking up from the other end.
	// Without this the behaviour half had to be found by reading every spec.
	specs, err := specsNaming(repo, owner)
	if err != nil {
		return Owners{}, err
	}
	return Owners{
		Found: true,
		Owner: owner,
		Map:   store.Coordinate{Kind: store.Decisions, Segments: []string{owner}}.String(),
		Specs: specs,
	}, nil
}

// specsNaming lists the capability specs that declare a surface.
func specsNaming(repo, id string) ([]string, error) {
	files, _, err := store.Walk(repo, store.Coordinate{Kind: store.Specs})
	if err != nil {
		return nil, err
	}
	found := []string{}
	for _, file := range files {
		if file.IsIndex {
			continue
		}
		record, _ := store.ReadRecord(filepath.Join(repo, store.Root, filepath.FromSlash(file.Path)), store.Specs)
		for _, component := range record.Components {
			if strings.EqualFold(component, id) {
				found = append(found, file.Path)
				break
			}
		}
	}
	return found, nil
}

// writeIndex creates a level's directory and its index, refusing to overwrite
// prose someone already wrote.
func writeIndex(repo string, coordinate store.Coordinate, index store.Index) error {
	dir := coordinate.Dir(repo)
	target := filepath.Join(dir, store.IndexFile)
	if _, err := os.Stat(target); err == nil {
		return finding.Errorf(finding.CodeUsage, "%s already exists", path.Join(coordinate.String(), store.IndexFile))
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return finding.Errorf(finding.CodeUsage, "create %s: %v", coordinate, err)
	}
	if err := os.WriteFile(target, store.RenderIndex(index), 0o644); err != nil {
		return finding.Errorf(finding.CodeUsage, "write %s: %v", target, err)
	}
	return nil
}
