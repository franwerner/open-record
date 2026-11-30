package verify

import (
	"strings"

	"github.com/franwerner/open-record/internal/check"
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// AddCheck declares item in checks.json after the same relational
// validation `validate` runs over every entry already there.
func AddCheck(repo string, item store.Check) error {
	set, err := store.LoadChecks(repo)
	if err != nil && !store.IsChecksUndeclared(err) {
		return err
	}
	// Same principle as actor add / component add: a checks.json that
	// exists is checked before anything else touches it, so writing over
	// a hand-edit never launders it into a hash that matches again. A
	// genuinely undeclared store has no file yet, so there is nothing to
	// have tampered with.
	if err == nil {
		if findings := store.VerifyChecks(repo, set); len(findings) > 0 {
			return findings[0]
		}
	}
	if set.Has(item.ID) {
		return finding.Errorf(finding.CodeUsage,
			"%q is already declared; there is no `check edit` — remove it with `openrecord check remove` and add it again", item.ID)
	}

	// The same relational validation validate runs over every entry
	// already in checks.json, run once more here before this one is
	// ever written — a missing or non-decision justified-by, a dangling
	// or empty enforces target, or a config file that does not exist
	// all refuse the write rather than landing and waiting for the next
	// validate to notice.
	if findings := check.CheckEntry(repo, item, store.ChecksFile); len(findings) > 0 {
		return findings[0]
	}

	set.Checks = append(set.Checks, item)
	if err := set.Save(repo); err != nil {
		return finding.Errorf(finding.CodeUsage, "write %s: %v", store.ChecksFile, err)
	}
	return nil
}

// RemoveCheck removes the declared check id from checks.json.
func RemoveCheck(repo, id string) error {
	set, err := store.LoadChecks(repo)
	if err != nil {
		return err
	}
	if findings := store.VerifyChecks(repo, set); len(findings) > 0 {
		return findings[0]
	}
	if !set.Has(id) {
		return finding.Errorf(finding.CodeUsage, "%q is not declared", id)
	}

	// Nothing else in the store ever references a check by id — unlike a
	// component or an actor, removing one orphans no record — so there is
	// nothing to hold this the way component remove / actor remove are
	// held by what still references them.
	kept := make([]store.Check, 0, len(set.Checks))
	for _, item := range set.Checks {
		if !strings.EqualFold(item.ID, id) {
			kept = append(kept, item)
		}
	}
	set.Checks = kept
	if err := set.Save(repo); err != nil {
		return finding.Errorf(finding.CodeUsage, "write %s: %v", store.ChecksFile, err)
	}
	return nil
}
