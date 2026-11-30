// Package records is the records feature (docs/ARCHITECTURE.md): writing and
// editing a record (`record write`, `record edit`), declaring the surfaces
// and actors a store names (`component …`, `actor …`), creating a level
// (`level add`) and validating a store (`validate`). Everything it reads or
// writes lives in .openrecord/, so it declares no ports: a body given in a
// file outside the store is read by cli and passed in.
package records

import (
	"os"
	"path"
	"path/filepath"

	"github.com/franwerner/open-record/internal/check"
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// Fields are a record's frontmatter as `record write` and `record edit`
// receive them. On an edit an empty string or list leaves the field as it is.
type Fields struct {
	Title, Description, Status string
	Components, Qualifies      []string
	InitiatedBy                []string
	Serves, DependsOn          []string
}

// WriteInput is `record write`: the path inside the store, the record's
// fields, and its whole body.
type WriteInput struct {
	Target string
	Fields Fields
	Body   string
}

// Written is what a write or an edit reports after the file is saved. Spec
// says which of the kind-specific fields apply: Anchors and ServedBy on a
// spec, Dependents on a decision.
type Written struct {
	Path       string
	Warnings   []finding.Finding
	Spec       bool
	Anchors    []string
	ServedBy   []string
	Dependents []string
}

// Write replaces (or creates) the record at in.Target whole. rejected holds
// the findings that stopped it, with Written.Path set; nothing is written
// then.
func Write(repo string, in WriteInput) (written Written, rejected []finding.Finding, err error) {
	coordinate, slug, err := store.RecordLocation(repo, in.Target)
	if err != nil {
		return Written{}, nil, err
	}
	relative := path.Join(coordinate.String(), slug+".md")
	full := filepath.Join(coordinate.Dir(repo), slug+".md")
	written.Path = relative

	// An existing file is replaced whole, with no flag — but replacing one
	// whose body no longer matches its stamped hash would silently launder a
	// hand-edit into a fresh, matching one. Checked before anything about
	// the new content, so a tampered record blocks the write exactly like a
	// tampered one blocks `record edit`, parse errors on the old file aside:
	// those are what this same write is about to replace.
	if existingRaw, readErr := os.ReadFile(full); readErr == nil {
		existing, _ := store.ParseRecord(existingRaw, coordinate.Kind, relative)
		if existing.BodyHash != "" && store.BodyHash(existing.Body) != existing.BodyHash {
			return written, []finding.Finding{
				finding.Errorf(finding.CodeBodyHashMismatch,
					"%s was changed outside the tool: its body no longer matches its stamped hash; restore it (e.g. from git) rather than writing over it", relative).At(relative),
			}, nil
		}
	}

	record := store.Record{
		Title:       in.Fields.Title,
		Description: in.Fields.Description,
		Status:      store.Status(in.Fields.Status),
		Components:  in.Fields.Components,
		Qualifies:   in.Fields.Qualifies,
		InitiatedBy: in.Fields.InitiatedBy,
		Serves:      in.Fields.Serves,
		DependsOn:   in.Fields.DependsOn,
		Body:        in.Body,
	}
	record.BodyHash = store.BodyHash(record.Body)
	rendered := store.RenderRecord(record, coordinate.Kind)

	findings, err := validateRendered(repo, rendered, coordinate, relative)
	if err != nil {
		return Written{}, nil, err
	}
	// Only an error stops the write. A warning is maintenance — a state with no
	// way out, a level growing flat — and refusing to record something over one
	// would make the store harder to keep than to abandon.
	if finding.HasError(findings) {
		return written, findings, nil
	}

	if err := os.WriteFile(full, rendered, 0o644); err != nil {
		return Written{}, nil, finding.Errorf(finding.CodeUsage, "write %s: %v", relative, err)
	}
	return saved(repo, relative, coordinate, record.Body, findings), nil, nil
}

// validateRendered runs every rule a record must pass over the file about to
// be written, sorted the way validate reports them.
func validateRendered(repo string, rendered []byte, coordinate store.Coordinate, relative string) ([]finding.Finding, error) {
	declared, err := store.LoadComponents(repo)
	if err != nil {
		return nil, err
	}
	actors, err := store.LoadActorsOrEmpty(repo)
	if err != nil {
		return nil, err
	}
	return check.Sorted(check.Record(rendered, coordinate, declared, actors, repo, relative)), nil
}

// saved is the report of a record just written at relative.
func saved(repo, relative string, coordinate store.Coordinate, body string, findings []finding.Finding) Written {
	written := Written{Path: relative, Warnings: warningsOnly(findings)}
	if coordinate.Kind == store.Specs {
		// A decision has no anchorable part — the file is its own unit — so the
		// field is omitted rather than reported empty, which would read as "this
		// record has none" instead of "this kind of record never has any".
		written.Spec = true
		written.Anchors = check.Anchors(body)
		// served_by is computed, never written, the same way anchors is derived
		// from the body rather than stamped by hand — so it is reported on every
		// spec, even one no decision serves yet, and omitted on a decision, which
		// cannot be served at all.
		written.ServedBy = check.ServedBy(repo, relative)
	} else {
		written.Dependents = check.Dependents(repo, relative)
	}
	return written
}

// warningsOnly keeps what did not stop the write, so a caller sees it without
// having to re-run validate.
func warningsOnly(findings []finding.Finding) []finding.Finding {
	kept := []finding.Finding{}
	for _, item := range findings {
		if item.Severity != finding.Error {
			kept = append(kept, item)
		}
	}
	return kept
}
