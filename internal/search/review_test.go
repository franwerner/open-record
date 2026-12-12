package search

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/franwerner/open-record/internal/finding"
)

var (
	createdAt = time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)
	reviewAt  = time.Date(2026, 11, 30, 11, 0, 0, 0, time.UTC)
)

// storedSearch saves a search serving recordA and discarding recordB.
func storedSearch(t *testing.T) (repo, id string) {
	t.Helper()
	repo = project(t)
	stored := New("S1", "m", Inputs{}, []Entry{{Path: recordA, Part: &Part{Line: 1, Text: "t\na"}}},
		[]Entry{{Path: recordB}}, createdAt)
	if err := Save(repo, stored); err != nil {
		t.Fatal(err)
	}
	return repo, stored.ID
}

func reviewing() Deps { return Deps{Clock: fixedClock{now: reviewAt}} }

func TestReviewFailuresAreCoded(t *testing.T) {
	repo, id := storedSearch(t)
	_, err := ReviewMark(reviewing(), repo, "nope", recordA, "governs")
	if f := wantCode(t, err, finding.CodeSearchNotFound); f.Message != `no stored search "nope"` {
		t.Errorf("message = %q", f.Message)
	}
	_, err = ReviewMark(reviewing(), repo, id, "decisions/x.md", "governs")
	if f := wantCode(t, err, finding.CodeRecordNotInSearch); f.Message != `decisions/x.md is neither served nor discarded in search "S1"` {
		t.Errorf("message = %q", f.Message)
	}
	_, err = ReviewMark(reviewing(), repo, id, recordA, "maybe")
	_ = wantCode(t, err, finding.CodeUsage)
	_, _, err = ReviewStatus(repo, "nope")
	_ = wantCode(t, err, finding.CodeSearchNotFound)
}

func TestReviewMarkingTheLastServedRecordCompletesTheSearch(t *testing.T) {
	repo, id := storedSearch(t)
	report, pending, err := ReviewStatus(repo, id)
	if err != nil || !pending || report.CompletedAt != nil {
		t.Fatalf("before marking: pending %v, completed %v, %v; want pending", pending, report.CompletedAt, err)
	}
	completed, err := ReviewMark(reviewing(), repo, id, recordB, "unrelated")
	if err != nil || completed != nil {
		t.Fatalf("marking a discarded record: completed %v, %v; want still incomplete", completed, err)
	}
	completed, err = ReviewMark(reviewing(), repo, id, recordA, "governs")
	if err != nil || completed == nil || !completed.Equal(reviewAt) {
		t.Fatalf("completed = %v, %v; want the clock's time", completed, err)
	}

	report, pending, err = ReviewStatus(repo, id)
	if err != nil || pending {
		t.Fatalf("after marking: pending %v, %v", pending, err)
	}
	if got := report.Served[recordA]; got != (StatusEntry{Verdict: "governs"}) {
		t.Errorf("served a = %+v", got)
	}
	if got := report.Discarded[recordB]; got != (StatusEntry{Verdict: "unrelated"}) {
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
		t.Errorf("report = %+v, want a without a verdict and no discarded entries", report)
	}
}

// A search stored before records stopped being opened carries a snapshot and
// opened_at on its entries; it still loads, is marked and completes.
func TestReviewReadsASearchStoredWithOpenedState(t *testing.T) {
	repo := project(t)
	old := `{
  "version": 1,
  "id": "OLD",
  "model": "m",
  "inputs": {"for": ["decisions/api"], "literal": ["x"], "semantic": "q", "context": "c"},
  "served": [
    {"path": "` + recordA + `", "content": "the snapshot", "opened_at": "2026-11-30T10:30:00Z", "verdict": "governs"},
    {"path": "` + recordB + `", "content": "another snapshot"}
  ],
  "discarded": [{"path": "` + recordC + `", "content": "read when opened", "opened_at": "2026-11-30T10:40:00Z"}],
  "created_at": "2026-11-30T10:00:00Z",
  "updated_at": "2026-11-30T10:40:00Z",
  "completed_at": null
}
`
	dir := filepath.Join(repo, ".openrecord", ".searches")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "OLD.json"), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}

	report, pending, err := ReviewStatus(repo, "OLD")
	if err != nil || !pending {
		t.Fatalf("status: pending %v, %v; want pending", pending, err)
	}
	if report.Served[recordA] != (StatusEntry{Verdict: "governs"}) || len(report.Discarded) != 0 {
		t.Errorf("report = %+v, want a governs and no discarded entries", report)
	}
	completed, err := ReviewMark(reviewing(), repo, "OLD", recordB, "unrelated")
	if err != nil || completed == nil {
		t.Fatalf("mark: completed %v, %v; want the search complete", completed, err)
	}
	// Its old "semantic" is read as one question and written back as such.
	raw, err := os.ReadFile(filepath.Join(dir, "OLD.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"questions": [
      "q"
    ]`) || strings.Contains(string(raw), `"semantic": "q"`) {
		t.Errorf("a marked old search keeps its question as questions:\n%s", raw)
	}
}
