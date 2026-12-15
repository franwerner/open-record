package search

import (
	"errors"
	"time"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// reviewFindingFor maps one of review's sentinel errors to the coded failure
// a caller acts on. Anything review did not name explicitly — a read failure
// opening a discarded record, for instance — is reported as a usage failure
// with whatever it said.
func reviewFindingFor(err error, id, path string) error {
	switch {
	case errors.Is(err, ErrSearchNotFound):
		return finding.Errorf(finding.CodeSearchNotFound, "no stored search %q", id)
	case errors.Is(err, ErrRecordNotInSearch):
		return finding.Errorf(finding.CodeRecordNotInSearch, "%s is neither served nor discarded in search %q", path, id)
	default:
		return finding.Errorf(finding.CodeUsage, "%v", err)
	}
}

// ReviewMark is `review mark`: it records verdict and its reason for a
// served or discarded path in the search stored in main under id, grants the search's session
// the served records now marked governs or contradicts (grantReviewed), and
// returns when the search was completed — nil while a served record still
// lacks a verdict.
//
// Marks of one search run one after the other (task 31): the search is
// locked from load to grant, so a mark never saves over another's verdict
// and the grant always matches the verdicts saved.
func ReviewMark(deps Deps, main, id, path, verdict, reason string) (*time.Time, error) {
	unlock, err := lockSearch(main, id)
	if err != nil {
		return nil, reviewFindingFor(err, id, path)
	}
	defer unlock() //nolint:errcheck // released on exit; a failed unlock is released by the OS when the process ends

	search, err := Load(main, id)
	if err != nil {
		return nil, reviewFindingFor(err, id, path)
	}
	if err := search.Mark(path, verdict, reason, deps.Clock.Now()); err != nil {
		return nil, reviewFindingFor(err, id, path)
	}
	if err := Save(main, search); err != nil {
		return nil, err
	}
	if err := grantReviewed(main, search); err != nil {
		return nil, err
	}
	return search.CompletedAt, nil
}

// ReviewGrantSource is the source of the grant review mark writes.
const ReviewGrantSource = "review"

// grantReviewed is task 28's read rule: the session that ran a search may
// read a served record once the review marks it governs or contradicts. It
// writes one grant per search (source "review", the search's id), rewritten
// on every mark from the search's current verdicts, so a record marked
// unrelated again is no longer granted by this search. Discarded records are
// never granted, whatever their verdict. A search without a session grants
// nothing.
func grantReviewed(main string, search *Search) error {
	if !store.ValidID(search.Session) {
		return nil
	}
	records := []string{}
	for _, entry := range search.Served {
		if entry.Verdict == VerdictGoverns || entry.Verdict == VerdictContradicts || entry.Verdict == VerdictRelated {
			records = append(records, entry.Path)
		}
	}
	return store.AddGrant(main, search.Session, store.Grant{ID: search.ID, Source: ReviewGrantSource, Records: records})
}

// SaveReviewed stores a search whose served records already carry their
// verdicts, as `impact --for-review` leaves them: complete from the start, and
// granted to its session like any reviewed search.
func SaveReviewed(main string, search *Search, now time.Time) error {
	search.CompletedAt = &now
	if err := Save(main, search); err != nil {
		return err
	}
	return grantReviewed(main, search)
}

// StatusEntry is what review status reports for one record: its verdict and
// the reason given with it, if it has one. A search stored before reasons
// existed reports a verdict with no reason.
type StatusEntry struct {
	Verdict string `json:"verdict,omitempty"`
	Reason  string `json:"reason,omitempty"`
}

// StatusReport is `review status`'s output: every served record, every
// discarded record that was marked, and when the search completed.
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
	search, err := Load(main, id)
	if err != nil {
		return StatusReport{}, false, reviewFindingFor(err, id, "")
	}

	served := map[string]StatusEntry{}
	pending := false
	for _, entry := range search.Served {
		served[entry.Path] = StatusEntry{Verdict: entry.Verdict, Reason: entry.Reason}
		if entry.Verdict == "" {
			pending = true
		}
	}
	discarded := map[string]StatusEntry{}
	for _, entry := range search.Discarded {
		if entry.Verdict == "" {
			continue
		}
		discarded[entry.Path] = StatusEntry{Verdict: entry.Verdict, Reason: entry.Reason}
	}

	return StatusReport{ID: search.ID, Served: served, Discarded: discarded, CompletedAt: search.CompletedAt}, pending, nil
}
