package search

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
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
	_, err := ReviewMark(reviewing(), repo, "nope", recordA, "governs", "why")
	if f := wantCode(t, err, finding.CodeSearchNotFound); f.Message != `no stored search "nope"` {
		t.Errorf("message = %q", f.Message)
	}
	_, err = ReviewMark(reviewing(), repo, id, "decisions/x.md", "governs", "why")
	if f := wantCode(t, err, finding.CodeRecordNotInSearch); f.Message != `decisions/x.md is neither served nor discarded in search "S1"` {
		t.Errorf("message = %q", f.Message)
	}
	_, err = ReviewMark(reviewing(), repo, id, recordA, "maybe", "why")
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
	completed, err := ReviewMark(reviewing(), repo, id, recordB, "unrelated", "why")
	if err != nil || completed != nil {
		t.Fatalf("marking a discarded record: completed %v, %v; want still incomplete", completed, err)
	}
	completed, err = ReviewMark(reviewing(), repo, id, recordA, "governs", "why")
	if err != nil || completed == nil || !completed.Equal(reviewAt) {
		t.Fatalf("completed = %v, %v; want the clock's time", completed, err)
	}

	report, pending, err = ReviewStatus(repo, id)
	if err != nil || pending {
		t.Fatalf("after marking: pending %v, %v", pending, err)
	}
	if got := report.Served[recordA]; got != (StatusEntry{Verdict: "governs", Reason: "why"}) {
		t.Errorf("served a = %+v", got)
	}
	if got := report.Discarded[recordB]; got != (StatusEntry{Verdict: "unrelated", Reason: "why"}) {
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
	completed, err := ReviewMark(reviewing(), repo, "OLD", recordB, "unrelated", "why")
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

// Task 28 S16: reading follows the review. Marking a served record governs
// or contradicts grants it to the search's session, under source "review"
// and the search's id; unrelated grants nothing, nor does a discarded record
// whatever its verdict. The grant follows the current verdicts, so marking a
// record unrelated again takes it back.
func TestReviewMarkGrantsWhatGovernsOrContradictsToTheSearchSession(t *testing.T) {
	const (
		governs     = "decisions/api/security/governs.md"
		contradicts = "decisions/api/security/contradicts.md"
		unrelated   = "decisions/api/security/unrelated.md"
		discarded   = "decisions/api/security/discarded.md"
	)
	repo := project(t)
	stored := New("S16", "m", Inputs{}, []Entry{{Path: governs}, {Path: contradicts}, {Path: unrelated}},
		[]Entry{{Path: discarded}}, createdAt)
	stored.Session = "session-16"
	if err := Save(repo, stored); err != nil {
		t.Fatal(err)
	}
	mark := func(path, verdict string) map[string]bool {
		t.Helper()
		if _, err := ReviewMark(reviewing(), repo, "S16", path, verdict, "why"); err != nil {
			t.Fatal(err)
		}
		granted, err := store.GrantedRecords(repo, "session-16")
		if err != nil {
			t.Fatal(err)
		}
		return granted
	}

	if got := mark(unrelated, VerdictUnrelated); len(got) != 0 {
		t.Errorf("after unrelated: granted %v, want nothing", got)
	}
	if got := mark(governs, VerdictGoverns); !reflect.DeepEqual(got, map[string]bool{governs: true}) {
		t.Errorf("after governs: granted %v", got)
	}
	if got := mark(contradicts, VerdictContradicts); !reflect.DeepEqual(got, map[string]bool{governs: true, contradicts: true}) {
		t.Errorf("after contradicts: granted %v", got)
	}
	if got := mark(discarded, VerdictGoverns); !reflect.DeepEqual(got, map[string]bool{governs: true, contradicts: true}) {
		t.Errorf("a discarded record marked governs: granted %v, want it left out", got)
	}
	if got := mark(governs, VerdictUnrelated); !reflect.DeepEqual(got, map[string]bool{contradicts: true}) {
		t.Errorf("after re-marking governs unrelated: granted %v, want it taken back", got)
	}

	raw, err := os.ReadFile(filepath.Join(repo, store.Root, store.GrantsDir, "session-16", "review-S16.json"))
	if err != nil {
		t.Fatalf("no review grant under the search's id: %v", err)
	}
	var grant store.Grant
	if err := json.Unmarshal(raw, &grant); err != nil || grant.Source != "review" || grant.ID != "S16" {
		t.Errorf("grant = %+v (%v), want source review and the search's id", grant, err)
	}
}

func TestReviewMarkOfASearchWithoutASessionGrantsNothing(t *testing.T) {
	repo, id := storedSearch(t)
	if _, err := ReviewMark(reviewing(), repo, id, recordA, VerdictGoverns, "why"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(repo, store.Root, store.GrantsDir)); !os.IsNotExist(err) {
		t.Errorf("a search without a session granted on review: %v", err)
	}
}

// Task 31: marks of one search that run at once are applied one after the
// other. Every verdict is kept, and the search's grant matches the final
// verdicts: what is marked governs is readable, what is marked unrelated is
// not.
func TestConcurrentMarksOfOneSearchKeepEveryVerdict(t *testing.T) {
	const records = 24
	repo := project(t)
	served := make([]Entry, records)
	for i := range served {
		served[i] = Entry{Path: fmt.Sprintf("decisions/api/security/r%02d.md", i)}
	}
	stored := New("S31", "m", Inputs{}, served, nil, createdAt)
	stored.Session = "session-31"
	if err := Save(repo, stored); err != nil {
		t.Fatal(err)
	}

	verdictOf := func(i int) string {
		if i%2 == 0 {
			return VerdictGoverns
		}
		return VerdictUnrelated
	}
	errs := make(chan error, records)
	for i := range records {
		go func() {
			_, err := ReviewMark(reviewing(), repo, "S31", served[i].Path, verdictOf(i), "why")
			errs <- err
		}()
	}
	for range records {
		if err := <-errs; err != nil {
			t.Errorf("a concurrent mark failed: %v", err)
		}
	}

	report, pending, err := ReviewStatus(repo, "S31")
	if err != nil {
		t.Fatalf("the search no longer loads: %v", err)
	}
	wantGranted := map[string]bool{}
	for i, entry := range served {
		if got := report.Served[entry.Path].Verdict; got != verdictOf(i) {
			t.Errorf("%s: verdict %q, want %q", entry.Path, got, verdictOf(i))
		}
		if verdictOf(i) == VerdictGoverns {
			wantGranted[entry.Path] = true
		}
	}
	if pending || report.CompletedAt == nil {
		t.Errorf("every served record was marked, but pending %v, completed %v", pending, report.CompletedAt)
	}
	granted, err := store.GrantedRecords(repo, "session-31")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(granted, wantGranted) {
		t.Errorf("granted %v, want exactly what is marked governs %v", granted, wantGranted)
	}
}
