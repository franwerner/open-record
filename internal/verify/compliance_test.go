package verify

import (
	"testing"

	"github.com/franwerner/open-record/internal/store"
)

func logImplemented(t *testing.T, repo, recordPath string) {
	t.Helper()
	compliance := store.Compliance{Events: []store.ComplianceEvent{{
		Event: store.EventImplemented, BodyHash: store.BodyHash(decisionBody), Date: "2026-01-01",
		VerifiedWith: []string{store.VerifiedWithChecks},
	}}}
	if err := compliance.Save(repo, recordPath); err != nil {
		t.Fatal(err)
	}
}

func TestComplianceStatusSortsRecordsAndFlagsPossiblyStaleFromGit(t *testing.T) {
	repo := verifyStore(t)
	logImplemented(t, repo, childDecision)
	deps, _ := newDeps()
	// An uncommitted change under src/api, which owns both decisions, and
	// one under .openrecord/, which owns nothing.
	deps.Git = fakeGit{repo: true, status: " M src/api/a.go\n?? .openrecord/x.json\n"}

	report, rejected, err := ComplianceStatus(deps, repo, nil)
	if err != nil || rejected != nil {
		t.Fatalf("rejected %v, err %v", rejected, err)
	}
	if report.UpToDate != 1 || joined(report.Unknown) != baseDecision {
		t.Errorf("up_to_date %d, unknown %v", report.UpToDate, report.Unknown)
	}
	// Only a record with a known state can be possibly stale.
	if joined(report.PossiblyStale) != childDecision {
		t.Errorf("possibly_stale = %v, want only %s", report.PossiblyStale, childDecision)
	}
	if report.Files != nil {
		t.Errorf("files = %v without --files", report.Files)
	}
}

func TestComplianceStatusReadsCommittedChangesSinceTheComplianceFile(t *testing.T) {
	repo := verifyStore(t)
	logImplemented(t, repo, childDecision)
	deps, _ := newDeps()
	deps.Git = fakeGit{repo: true, logRef: "abc123\n", diff: "src/api/b.go\n"}

	report, _, err := ComplianceStatus(deps, repo, []string{"src/api/b.go"})
	if err != nil {
		t.Fatal(err)
	}
	if joined(report.PossiblyStale) != childDecision {
		t.Errorf("possibly_stale = %v, want %s from the committed diff", report.PossiblyStale, childDecision)
	}
	if owners := report.Files["src/api/b.go"]; len(owners) != 1 || owners[0] != "api" {
		t.Errorf("files = %v", report.Files)
	}
}

func TestComplianceStatusOutsideGitNeverReportsPossiblyStale(t *testing.T) {
	repo := verifyStore(t)
	logImplemented(t, repo, childDecision)
	deps, _ := newDeps()
	deps.Git = fakeGit{repo: false, status: " M src/api/a.go\n"}

	report, _, err := ComplianceStatus(deps, repo, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.PossiblyStale) != 0 || report.UpToDate != 1 {
		t.Errorf("report = %+v", report)
	}
}
