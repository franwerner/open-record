package search

import (
	"strings"
	"testing"
	"time"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/review"
)

var (
	createdAt = time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)
	reviewAt  = time.Date(2026, 11, 30, 11, 0, 0, 0, time.UTC)
)

// storedSearch saves a search serving recordA (snapshot "snapshot of a") and
// discarding recordB, whose current file is in the store.
func storedSearch(t *testing.T) (repo, id string) {
	t.Helper()
	repo = project(t)
	writeRecord(t, repo, recordB, "b", "current b")
	stored := review.New("S1", "m", review.Inputs{}, []review.Entry{{Path: recordA, Content: "snapshot of a"}},
		[]review.Entry{{Path: recordB}}, createdAt)
	if err := review.Save(repo, stored); err != nil {
		t.Fatal(err)
	}
	return repo, stored.ID
}

func reviewing() Deps { return Deps{Clock: fixedClock{now: reviewAt}} }

func TestReviewOpenServedReturnsTheSnapshotAndRecordsTheOpen(t *testing.T) {
	repo, id := storedSearch(t)
	content, err := ReviewOpen(reviewing(), repo, repo, id, recordA)
	if err != nil {
		t.Fatal(err)
	}
	if content != "snapshot of a" {
		t.Errorf("content = %q, want the snapshot", content)
	}
	stored, _ := review.Load(repo, id)
	if opened := stored.Served[0].OpenedAt; opened == nil || !opened.Equal(reviewAt) {
		t.Errorf("opened_at = %v, want the clock's time", opened)
	}
}

func TestReviewOpenDiscardedReadsTheCurrentFile(t *testing.T) {
	repo, id := storedSearch(t)
	content, err := ReviewOpen(reviewing(), repo, repo, id, recordB)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(content, "current b\n") {
		t.Errorf("content = %q, want the current file", content)
	}
	stored, _ := review.Load(repo, id)
	if len(stored.Served) != 1 || stored.Discarded[0].OpenedAt == nil {
		t.Errorf("served %d, discarded %+v: want b opened and still discarded", len(stored.Served), stored.Discarded[0])
	}
}

func TestReviewFailuresAreCoded(t *testing.T) {
	repo, id := storedSearch(t)
	_, err := ReviewOpen(reviewing(), repo, repo, "nope", recordA)
	if f := wantCode(t, err, finding.CodeSearchNotFound); f.Message != `no stored search "nope"` {
		t.Errorf("message = %q", f.Message)
	}
	_, err = ReviewOpen(reviewing(), repo, repo, id, "decisions/x.md")
	if f := wantCode(t, err, finding.CodeRecordNotInSearch); f.Message != `decisions/x.md is neither served nor discarded in search "S1"` {
		t.Errorf("message = %q", f.Message)
	}
	_, err = ReviewMark(reviewing(), repo, id, recordA, "governs")
	wantOpened := recordA + ` has not been opened in search "S1"; run ` + "`openrecord review open S1 " + recordA + "` first"
	if f := wantCode(t, err, finding.CodeRecordNotOpened); f.Message != wantOpened {
		t.Errorf("message = %q, want %q", f.Message, wantOpened)
	}
	_, err = ReviewMark(reviewing(), repo, id, recordA, "maybe")
	wantCode(t, err, finding.CodeUsage)
	_, _, err = ReviewStatus(repo, "nope")
	wantCode(t, err, finding.CodeSearchNotFound)
}

func TestReviewMarkingTheLastServedRecordCompletesTheSearch(t *testing.T) {
	repo, id := storedSearch(t)
	report, pending, err := ReviewStatus(repo, id)
	if err != nil || !pending || report.CompletedAt != nil {
		t.Fatalf("before marking: pending %v, completed %v, %v; want pending", pending, report.CompletedAt, err)
	}
	if _, err := ReviewOpen(reviewing(), repo, repo, id, recordB); err != nil {
		t.Fatal(err)
	}
	completed, err := ReviewMark(reviewing(), repo, id, recordB, "unrelated")
	if err != nil || completed != nil {
		t.Fatalf("marking a discarded record: completed %v, %v; want still incomplete", completed, err)
	}
	if _, err := ReviewOpen(reviewing(), repo, repo, id, recordA); err != nil {
		t.Fatal(err)
	}
	completed, err = ReviewMark(reviewing(), repo, id, recordA, "governs")
	if err != nil || completed == nil || !completed.Equal(reviewAt) {
		t.Fatalf("completed = %v, %v; want the clock's time", completed, err)
	}

	report, pending, err = ReviewStatus(repo, id)
	if err != nil || pending {
		t.Fatalf("after marking: pending %v, %v", pending, err)
	}
	if got := report.Served[recordA]; got != (StatusEntry{Opened: true, Verdict: "governs"}) {
		t.Errorf("served a = %+v", got)
	}
	if got := report.Discarded[recordB]; got != (StatusEntry{Opened: true, Verdict: "unrelated"}) {
		t.Errorf("discarded b = %+v", got)
	}
}

func TestReviewStatusLeavesUntouchedDiscardedRecordsOut(t *testing.T) {
	repo, id := storedSearch(t)
	report, _, err := ReviewStatus(repo, id)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Discarded) != 0 || report.Served[recordA] != (StatusEntry{}) {
		t.Errorf("report = %+v, want a unopened and no discarded entries", report)
	}
}
