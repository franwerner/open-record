package search

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/franwerner/open-record/internal/store"
)

func at(seconds int) time.Time {
	return time.Date(2026, 10, 4, 0, 0, 0, 0, time.UTC).Add(time.Duration(seconds) * time.Second)
}

func TestNewIDFormatAndUniqueness(t *testing.T) {
	now := time.Date(2026, 10, 4, 15, 30, 12, 0, time.UTC)
	id := NewID(now)

	want := "20261004T153012Z-"
	if len(id) != len(want)+6 || id[:len(want)] != want {
		t.Fatalf("NewID = %q, want prefix %q plus 6 hex characters", id, want)
	}

	ids := map[string]bool{}
	for i := 0; i < 50; i++ {
		ids[NewID(now)] = true
	}
	if len(ids) != 50 {
		t.Errorf("NewID collided across %d calls at the same instant: got %d distinct ids", 50, len(ids))
	}
}

// A served or a discarded record is marked straight away: nothing has to be
// opened first.
func TestMarkNeedsNoOpen(t *testing.T) {
	s := New("id1", "model", Inputs{}, []Entry{{Path: "p.md"}}, []Entry{{Path: "d.md"}}, at(0))

	if err := s.Mark("p.md", VerdictGoverns, "why", at(5)); err != nil {
		t.Errorf("served: %v", err)
	}
	if err := s.Mark("d.md", VerdictUnrelated, "why", at(6)); err != nil {
		t.Errorf("discarded: %v", err)
	}
	if s.Served[0].Verdict != VerdictGoverns || s.Discarded[0].Verdict != VerdictUnrelated {
		t.Errorf("verdicts = %q, %q", s.Served[0].Verdict, s.Discarded[0].Verdict)
	}
	if !s.UpdatedAt.Equal(at(6)) {
		t.Errorf("UpdatedAt = %v, want %v", s.UpdatedAt, at(6))
	}
}

func TestInvalidVerdictStoresNothing(t *testing.T) {
	s := New("id1", "model", Inputs{}, []Entry{{Path: "p.md"}}, nil, at(0))

	if err := s.Mark("p.md", "maybe", "why", at(5)); !errors.Is(err, ErrInvalidVerdict) {
		t.Errorf("err = %v, want ErrInvalidVerdict", err)
	}
	if s.Served[0].Verdict != "" {
		t.Error("an invalid verdict was stored")
	}
	if s.CompletedAt != nil {
		t.Error("an invalid mark must not complete the search")
	}
}

func TestLastMarkSetsCompletedAt(t *testing.T) {
	s := New("id1", "model", Inputs{}, []Entry{{Path: "a.md"}, {Path: "b.md"}}, nil, at(0))

	if err := s.Mark("a.md", VerdictGoverns, "why", at(2)); err != nil {
		t.Fatal(err)
	}
	if s.CompletedAt != nil {
		t.Fatal("completed after only one of two served records was marked")
	}

	if err := s.Mark("b.md", VerdictUnrelated, "why", at(3)); err != nil {
		t.Fatal(err)
	}
	if s.CompletedAt == nil || !s.CompletedAt.Equal(at(3)) {
		t.Errorf("CompletedAt = %v, want %v", s.CompletedAt, at(3))
	}
}

func TestDiscardedMarkNeverCompletes(t *testing.T) {
	s := New("id1", "model", Inputs{}, []Entry{{Path: "a.md"}}, []Entry{{Path: "d.md"}}, at(0))

	// Mark the discarded record, but leave the one served record unmarked —
	// completing the discarded mark must never substitute for it.
	if err := s.Mark("d.md", VerdictGoverns, "why", at(2)); err != nil {
		t.Fatal(err)
	}
	if s.CompletedAt != nil {
		t.Error("marking a discarded record completed the search")
	}
	if len(s.Served) != 1 || s.Served[0].Verdict != "" {
		t.Error("marking a discarded record affected the served list")
	}
}

func TestEmptyServedCompletesAtCreation(t *testing.T) {
	s := New("id1", "model", Inputs{}, nil, []Entry{{Path: "d.md"}}, at(0))
	if s.CompletedAt == nil || !s.CompletedAt.Equal(at(0)) {
		t.Errorf("CompletedAt = %v, want creation time %v for a search with nothing served", s.CompletedAt, at(0))
	}
}

func TestMarkAgainReplacesTheEarlierVerdict(t *testing.T) {
	s := New("id1", "model", Inputs{}, []Entry{{Path: "a.md"}}, nil, at(0))
	if err := s.Mark("a.md", VerdictGoverns, "why", at(2)); err != nil {
		t.Fatal(err)
	}
	if err := s.Mark("a.md", VerdictUnrelated, "why", at(3)); err != nil {
		t.Fatal(err)
	}
	if s.Served[0].Verdict != VerdictUnrelated {
		t.Errorf("Verdict = %q, want the replaced value", s.Served[0].Verdict)
	}
}

// Task 28 S18: the reason is stored trimmed next to the verdict, and a
// re-mark replaces both.
func TestMarkStoresTheReasonAndMarkingAgainReplacesIt(t *testing.T) {
	s := New("id1", "model", Inputs{}, []Entry{{Path: "a.md"}}, nil, at(0))
	if err := s.Mark("a.md", VerdictGoverns, "  sets the rule  ", at(2)); err != nil {
		t.Fatal(err)
	}
	if got := s.Served[0]; got.Verdict != VerdictGoverns || got.Reason != "sets the rule" {
		t.Errorf("entry = %+v, want governs with the trimmed reason", got)
	}
	if err := s.Mark("a.md", VerdictUnrelated, "names it in passing", at(3)); err != nil {
		t.Fatal(err)
	}
	if got := s.Served[0]; got.Verdict != VerdictUnrelated || got.Reason != "names it in passing" {
		t.Errorf("entry = %+v, want both replaced", got)
	}
}

// Task 28 S18: a verdict without a one-line reason is refused and changes
// nothing — not the verdict, not the reason, not UpdatedAt or completion.
func TestMarkWithoutAOneLineReasonStoresNothing(t *testing.T) {
	for reason, want := range map[string]error{
		"":                  ErrMissingReason,
		"   ":               ErrMissingReason,
		"first\nsecond":     ErrReasonNotOneLine,
		"first\r\nsecond":   ErrReasonNotOneLine,
		"first\u2028second": ErrReasonNotOneLine,
		"first\vsecond":     ErrReasonNotOneLine,
	} {
		s := New("id1", "model", Inputs{}, []Entry{{Path: "a.md", Verdict: VerdictGoverns, Reason: "earlier"}}, nil, at(0))
		s.CompletedAt = nil
		if err := s.Mark("a.md", VerdictUnrelated, reason, at(5)); !errors.Is(err, want) {
			t.Errorf("reason %q: err = %v, want %v", reason, err, want)
		}
		if got := s.Served[0]; got.Verdict != VerdictGoverns || got.Reason != "earlier" {
			t.Errorf("reason %q: entry = %+v, want it untouched", reason, got)
		}
		if !s.UpdatedAt.Equal(at(0)) || s.CompletedAt != nil {
			t.Errorf("reason %q: UpdatedAt %v, CompletedAt %v, want both untouched", reason, s.UpdatedAt, s.CompletedAt)
		}
	}
}

func TestMarkUnknownTargetFails(t *testing.T) {
	s := New("id1", "model", Inputs{}, []Entry{{Path: "a.md"}}, nil, at(0))
	if err := s.Mark("unknown.md", VerdictGoverns, "why", at(1)); !errors.Is(err, ErrRecordNotInSearch) {
		t.Errorf("err = %v, want ErrRecordNotInSearch", err)
	}
}

func TestSaveWritesAtomicallyWithNoLeftoverTmpAndCreatesGitignore(t *testing.T) {
	repo := t.TempDir()
	s := New("20261004T153012Z-abcdef", "model", Inputs{For: []string{"decisions/api"}}, []Entry{{Path: "a.md"}}, nil, at(0))

	if err := Save(repo, s); err != nil {
		t.Fatalf("Save: %v", err)
	}

	dir := filepath.Join(repo, store.Root, searchesDirName)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) == ".tmp" {
			t.Errorf("leftover temp file: %s", entry.Name())
		}
	}

	gitignore, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatalf("reading .gitignore: %v", err)
	}
	if string(gitignore) != "*\n" {
		t.Errorf(".gitignore = %q, want \"*\\n\"", string(gitignore))
	}

	if _, err := os.Stat(filepath.Join(dir, s.ID+".json")); err != nil {
		t.Errorf("the search file was not written: %v", err)
	}
}

func TestLoadRoundTripsASavedSearch(t *testing.T) {
	repo := t.TempDir()
	s := New("20261004T153012Z-abcdef", "model",
		Inputs{For: []string{"decisions/api"}, Literal: []string{"rate"}, Questions: []string{"q", "r"}, Context: "ctx"},
		[]Entry{{Path: "a.md", Part: &Part{Line: 7, Text: "## Decision\n\nthe part"}, Literal: &Literal{Terms: []string{"rate"}, Line: 1, Text: "t", Hits: 1}}},
		[]Entry{{Path: "b.md"}}, at(0))

	if err := Save(repo, s); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, err := Load(repo, s.ID)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.ID != s.ID || loaded.Model != s.Model || len(loaded.Served) != 1 || len(loaded.Discarded) != 1 {
		t.Fatalf("round trip mismatch: %+v", loaded)
	}
	if loaded.Served[0].Literal == nil || loaded.Served[0].Literal.Text != "t" {
		t.Errorf("literal metadata did not round-trip: %+v", loaded.Served[0])
	}
	if part := loaded.Served[0].Part; part == nil || *part != (Part{Line: 7, Text: "## Decision\n\nthe part"}) {
		t.Errorf("part did not round-trip: %+v", part)
	}
	if !reflect.DeepEqual(loaded.Inputs.Questions, []string{"q", "r"}) {
		t.Errorf("questions = %q, want both, in order", loaded.Inputs.Questions)
	}
	raw, err := os.ReadFile(filepath.Join(searchesDir(repo), s.ID+".json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"questions": [`) || strings.Contains(string(raw), `"semantic":`) {
		t.Errorf("stored inputs must be written as questions, never semantic:\n%s", raw)
	}
}

// Load never writes: reading a search twice, or reading it and doing nothing
// with it, must leave the file exactly as Save left it.
func TestLoadIsReadOnly(t *testing.T) {
	repo := t.TempDir()
	s := New("20261004T153012Z-abcdef", "model", Inputs{}, []Entry{{Path: "a.md"}}, nil, at(0))
	if err := Save(repo, s); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(searchesDir(repo), s.ID+".json")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := Load(repo, s.ID); err != nil {
		t.Fatal(err)
	}

	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Error("Load changed the file on disk")
	}
}

func TestLoadUnknownIDFails(t *testing.T) {
	repo := t.TempDir()
	if _, err := Load(repo, "does-not-exist"); !errors.Is(err, ErrSearchNotFound) {
		t.Errorf("err = %v, want ErrSearchNotFound", err)
	}
}

func TestLoadRefusesAnIDShapedLikeAPath(t *testing.T) {
	repo := t.TempDir()
	for _, bad := range []string{"../escape", "a/b", `a\b`, ""} {
		if _, err := Load(repo, bad); !errors.Is(err, ErrSearchNotFound) {
			t.Errorf("Load(%q) err = %v, want ErrSearchNotFound", bad, err)
		}
	}
}

// A search stored before --question replaced --semantic carries one
// "semantic" string: it loads as the one question it was.
func TestLoadReadsAnOldSemanticAsOneQuestion(t *testing.T) {
	repo := t.TempDir()
	dir := searchesDir(repo)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	old := `{"version": 1, "id": "OLD", "model": "m",
  "inputs": {"for": [], "literal": ["x"], "semantic": "how are tokens checked", "context": "c"},
  "served": [], "discarded": [], "created_at": "2026-11-30T10:00:00Z", "updated_at": "2026-11-30T10:00:00Z", "completed_at": null}`
	if err := os.WriteFile(filepath.Join(dir, "OLD.json"), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(repo, "OLD")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"how are tokens checked"}; !reflect.DeepEqual(loaded.Inputs.Questions, want) {
		t.Errorf("questions = %q, want %q", loaded.Inputs.Questions, want)
	}
	if loaded.Inputs.Context != "c" || !reflect.DeepEqual(loaded.Inputs.Literal, []string{"x"}) {
		t.Errorf("inputs = %+v, want the rest read as before", loaded.Inputs)
	}
}

// Task 31: two saves of the same search at once must never share a temporary
// file: each succeeds, and the search left behind loads.
func TestConcurrentSavesOfOneSearchNeverCollide(t *testing.T) {
	repo := t.TempDir()
	const writers = 32
	errs := make(chan error, writers)
	for i := range writers {
		go func() {
			s := New("20261004T153012Z-abcdef", "model", Inputs{}, []Entry{{Path: fmt.Sprintf("r%d.md", i)}}, nil, at(0))
			errs <- Save(repo, s)
		}()
	}
	for range writers {
		if err := <-errs; err != nil {
			t.Errorf("a concurrent save failed: %v", err)
		}
	}
	if _, err := Load(repo, "20261004T153012Z-abcdef"); err != nil {
		t.Errorf("the search left behind does not load: %v", err)
	}
	entries, err := os.ReadDir(filepath.Join(repo, store.Root, searchesDirName))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) == ".tmp" {
			t.Errorf("leftover temp file: %s", entry.Name())
		}
	}
}
