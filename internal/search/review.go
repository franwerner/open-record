package search

import (
	"errors"
	"time"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/review"
)

// reviewFindingFor maps one of review's sentinel errors to the coded failure
// a caller acts on. Anything review did not name explicitly — a read failure
// opening a discarded record, for instance — is reported as a usage failure
// with whatever it said.
func reviewFindingFor(err error, id, path string) error {
	switch {
	case errors.Is(err, review.ErrSearchNotFound):
		return finding.Errorf(finding.CodeSearchNotFound, "no stored search %q", id)
	case errors.Is(err, review.ErrRecordNotInSearch):
		return finding.Errorf(finding.CodeRecordNotInSearch, "%s is neither served nor discarded in search %q", path, id)
	case errors.Is(err, review.ErrRecordNotOpened):
		return finding.Errorf(finding.CodeRecordNotOpened,
			"%s has not been opened in search %q; run `openrecord review open %s %s` first", path, id, id, path)
	default:
		return finding.Errorf(finding.CodeUsage, "%v", err)
	}
}

// ReviewOpen is `review open`: it records that path was opened in the search
// stored in main under id and returns what to read — the snapshot of a
// served record, the current file in repo for a discarded one.
func ReviewOpen(deps Deps, repo, main, id, path string) (string, error) {
	search, err := review.Load(main, id)
	if err != nil {
		return "", reviewFindingFor(err, id, path)
	}
	entry, err := search.Open(path, readStoreFile(repo), deps.Clock.Now())
	if err != nil {
		return "", reviewFindingFor(err, id, path)
	}
	if err := review.Save(main, search); err != nil {
		return "", err
	}
	return entry.Content, nil
}

// ReviewMark is `review mark`: it records verdict for an opened path in the
// search stored in main under id, and returns when the search was completed
// — nil while a served record still lacks a verdict.
func ReviewMark(deps Deps, main, id, path, verdict string) (*time.Time, error) {
	search, err := review.Load(main, id)
	if err != nil {
		return nil, reviewFindingFor(err, id, path)
	}
	if err := search.Mark(path, verdict, deps.Clock.Now()); err != nil {
		return nil, reviewFindingFor(err, id, path)
	}
	if err := review.Save(main, search); err != nil {
		return nil, err
	}
	return search.CompletedAt, nil
}

// StatusEntry is what review status reports for one record: whether it was
// opened, and its verdict if it has one.
type StatusEntry struct {
	Opened  bool   `json:"opened"`
	Verdict string `json:"verdict,omitempty"`
}

// StatusReport is `review status`'s output: every served record, every
// discarded record that was opened or marked, and when the search completed.
type StatusReport struct {
	ID          string                 `json:"id"`
	Served      map[string]StatusEntry `json:"served"`
	Discarded   map[string]StatusEntry `json:"discarded,omitempty"`
	CompletedAt *time.Time             `json:"completed_at"`
}

// ReviewStatus is `review status`. It never mutates: it reads the search
// stored in main under id and reports what is there, and whether a served
// record still lacks a verdict.
func ReviewStatus(main, id string) (StatusReport, bool, error) {
	search, err := review.Load(main, id)
	if err != nil {
		return StatusReport{}, false, reviewFindingFor(err, id, "")
	}

	served := map[string]StatusEntry{}
	pending := false
	for _, entry := range search.Served {
		served[entry.Path] = StatusEntry{Opened: entry.OpenedAt != nil, Verdict: entry.Verdict}
		if entry.Verdict == "" {
			pending = true
		}
	}
	discarded := map[string]StatusEntry{}
	for _, entry := range search.Discarded {
		if entry.OpenedAt == nil && entry.Verdict == "" {
			continue
		}
		discarded[entry.Path] = StatusEntry{Opened: entry.OpenedAt != nil, Verdict: entry.Verdict}
	}

	return StatusReport{ID: search.ID, Served: served, Discarded: discarded, CompletedAt: search.CompletedAt}, pending, nil
}
