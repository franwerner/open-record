package cli

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/search"
	"github.com/franwerner/open-record/internal/store"
)

// seedSearch writes a stored search directly, the way review_test.go seeds a
// fixture for commands that only consume a search — `search` itself (the
// command that creates one) is a later phase.
func seedSearch(t *testing.T, repo string, served, discarded []search.Entry) *search.Search {
	t.Helper()
	s := search.New("20261004T000000Z-abcdef", "model", search.Inputs{}, served, discarded, time.Date(2026, 10, 4, 0, 0, 0, 0, time.UTC))
	if err := search.Save(repo, s); err != nil {
		t.Fatal(err)
	}
	return s
}

// `review open` is gone: a served record is judged from its part, and read
// from its file when it has to change.
func TestReviewOpenIsAnUnknownCommand(t *testing.T) {
	repo := project(t)
	s := seedSearch(t, repo, []search.Entry{{Path: "a.md"}}, nil)

	code, stdout, stderr := runIn(t, repo, "review", "open", s.ID, "a.md")
	if code != exitUsage {
		t.Fatalf("review open exit = %d, want %d (stderr: %s)", code, exitUsage, stderr)
	}
	if f := decode[finding.Finding](t, stderr); f.Code != finding.CodeUnknownCommand {
		t.Errorf("code = %q, want %q", f.Code, finding.CodeUnknownCommand)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want nothing", stdout)
	}
}

// A served or a discarded record is marked straight away, never opened first.
func TestReviewMarkARecordNeverOpened(t *testing.T) {
	repo := project(t)
	s := seedSearch(t, repo, []search.Entry{{Path: "a.md"}}, []search.Entry{{Path: "b.md"}})

	for path, verdict := range map[string]string{"a.md": "governs", "b.md": "unrelated"} {
		stdout := mustRun(t, repo, "review", "mark", s.ID, path, "--verdict", verdict, "--reason", "why")
		if !strings.Contains(stdout, `"verdict": "`+verdict+`"`) {
			t.Errorf("mark %s: stdout = %s, want the verdict", path, stdout)
		}
	}
	reloaded, err := search.Load(repo, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Served[0].Verdict != "governs" || reloaded.Discarded[0].Verdict != "unrelated" {
		t.Errorf("stored verdicts = %q, %q", reloaded.Served[0].Verdict, reloaded.Discarded[0].Verdict)
	}
}

func TestReviewMarkInvalidVerdictIsAUsageFailure(t *testing.T) {
	repo := project(t)
	s := seedSearch(t, repo, []search.Entry{{Path: "a.md"}}, nil)

	code, _, stderr := runIn(t, repo, "review", "mark", s.ID, "a.md", "--verdict", "maybe", "--reason", "why")
	if code != exitFailure && code != 2 {
		t.Errorf("exit = %d, want a failure", code)
	}
	if !strings.Contains(stderr, "usage") {
		t.Errorf("stderr = %q, want a usage failure", stderr)
	}

	reloaded, err := search.Load(repo, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Served[0].Verdict != "" {
		t.Error("an invalid verdict was stored")
	}
}

func TestReviewStatusExitCodesFollowCompletion(t *testing.T) {
	repo := project(t)
	s := seedSearch(t, repo,
		[]search.Entry{{Path: "a.md"}, {Path: "b.md"}}, nil)

	if code, _, _ := runIn(t, repo, "review", "status", s.ID); code == exitOK {
		t.Error("status exited 0 while both served records lack a verdict")
	}

	mustRun(t, repo, "review", "mark", s.ID, "a.md", "--verdict", "governs", "--reason", "why")
	if code, _, _ := runIn(t, repo, "review", "status", s.ID); code == exitOK {
		t.Error("status exited 0 while one served record still lacks a verdict")
	}

	mustRun(t, repo, "review", "mark", s.ID, "b.md", "--verdict", "unrelated", "--reason", "why")
	code, stdout, stderr := runIn(t, repo, "review", "status", s.ID)
	if code != exitOK {
		t.Fatalf("status failed once every served record has a verdict: exit %d (%s)", code, stderr)
	}
	if !strings.Contains(stdout, `"governs"`) || !strings.Contains(stdout, `"unrelated"`) {
		t.Errorf("stdout = %s, want both verdicts reported", stdout)
	}
}

func TestReviewStatusUnknownIDFails(t *testing.T) {
	repo := project(t)
	if code, _, stderr := runIn(t, repo, "review", "status", "does-not-exist"); code == exitOK {
		t.Errorf("status on an unknown id was accepted: %s", stderr)
	}
}

func TestReviewLastMarkCompletesAndAdvancesCompletedAt(t *testing.T) {
	repo := project(t)
	s := seedSearch(t, repo, []search.Entry{{Path: "a.md"}}, nil)
	stdout := mustRun(t, repo, "review", "mark", s.ID, "a.md", "--verdict", "contradicts", "--reason", "why")
	if !strings.Contains(stdout, `"completed_at"`) {
		t.Fatalf("mark response does not carry completed_at: %s", stdout)
	}

	reloaded, err := search.Load(repo, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.CompletedAt == nil {
		t.Error("the search was not completed after its only served record was marked")
	}
}

// readTree maps every file under dir to its bytes, so a refused mark can be
// shown to have written nothing.
func readTree(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		raw, err := os.ReadFile(path)
		files[path] = string(raw)
		return err
	})
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return files
}

// Task 28 S18: every verdict carries its reason. The reason is stored trimmed
// next to the verdict, a re-mark replaces both, and status shows it.
func TestReviewMarkStoresItsReasonAndStatusShowsIt(t *testing.T) {
	repo := project(t)
	s := seedSearch(t, repo, []search.Entry{{Path: "a.md"}}, []search.Entry{{Path: "b.md"}})

	stdout := mustRun(t, repo, "review", "mark", s.ID, "a.md", "--verdict", "governs", "--reason", "  sets the retry rule this change edits  ")
	if got := decode[map[string]any](t, stdout)["reason"]; got != "sets the retry rule this change edits" {
		t.Errorf("mark reason = %v, want the trimmed reason", got)
	}
	mustRun(t, repo, "review", "mark", s.ID, "b.md", "--verdict", "unrelated", "--reason", "about billing, not retries")

	reloaded, err := search.Load(repo, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := reloaded.Served[0]; got.Verdict != "governs" || got.Reason != "sets the retry rule this change edits" {
		t.Errorf("served entry = %+v", got)
	}
	if got := reloaded.Discarded[0]; got.Verdict != "unrelated" || got.Reason != "about billing, not retries" {
		t.Errorf("discarded entry = %+v", got)
	}

	mustRun(t, repo, "review", "mark", s.ID, "a.md", "--verdict", "unrelated", "--reason", "only names retries in passing")
	status := decode[search.StatusReport](t, mustRun(t, repo, "review", "status", s.ID))
	if got := status.Served["a.md"]; got != (search.StatusEntry{Verdict: "unrelated", Reason: "only names retries in passing"}) {
		t.Errorf("status served a.md = %+v, want the re-marked verdict and reason", got)
	}
	if got := status.Discarded["b.md"]; got != (search.StatusEntry{Verdict: "unrelated", Reason: "about billing, not retries"}) {
		t.Errorf("status discarded b.md = %+v", got)
	}
}

// Task 28 S18: a mark without a one-line reason, or with more than one path,
// is a usage failure that writes nothing: the stored search and the session's
// grants stay byte for byte as they were.
func TestReviewMarkWithoutAOneLineReasonOrWithTwoPathsWritesNothing(t *testing.T) {
	repo := project(t)
	s := search.New("20261004T000000Z-abcdef", "model", search.Inputs{},
		[]search.Entry{{Path: "a.md"}, {Path: "b.md"}}, nil, time.Date(2026, 10, 4, 0, 0, 0, 0, time.UTC))
	s.Session = "session-18"
	if err := search.Save(repo, s); err != nil {
		t.Fatal(err)
	}
	mustRun(t, repo, "review", "mark", s.ID, "a.md", "--verdict", "governs", "--reason", "sets the rule")
	before := readTree(t, filepath.Join(repo, store.Root))

	for name, args := range map[string][]string{
		"no reason":         {s.ID, "b.md", "--verdict", "governs"},
		"empty reason":      {s.ID, "b.md", "--verdict", "governs", "--reason", ""},
		"blank reason":      {s.ID, "b.md", "--verdict", "governs", "--reason", "   "},
		"two-line reason":   {s.ID, "b.md", "--verdict", "governs", "--reason", "first line\nsecond line"},
		"line separator":    {s.ID, "b.md", "--verdict", "governs", "--reason", "first line\u2028second line"},
		"two paths":         {s.ID, "a.md", "b.md", "--verdict", "unrelated", "--reason", "neither applies"},
		"path after flags":  {s.ID, "a.md", "--verdict", "unrelated", "--reason", "neither applies", "b.md"},
		"no path, a reason": {s.ID, "--verdict", "unrelated", "--reason", "neither applies"},
	} {
		code, stdout, stderr := runIn(t, repo, append([]string{"review", "mark"}, args...)...)
		if code != exitFailure {
			t.Errorf("%s: exit = %d, want %d (stderr: %s)", name, code, exitFailure, stderr)
			continue
		}
		if f := decode[finding.Finding](t, stderr); f.Code != finding.CodeUsage {
			t.Errorf("%s: code = %q, want %q", name, f.Code, finding.CodeUsage)
		}
		if stdout != "" {
			t.Errorf("%s: stdout = %q, want nothing", name, stdout)
		}
		if after := readTree(t, filepath.Join(repo, store.Root)); !reflect.DeepEqual(after, before) {
			t.Errorf("%s: the store changed:\nbefore %v\nafter  %v", name, before, after)
		}
	}
}

// A search stored before reasons existed still loads, is marked and is shown:
// its old verdicts carry no reason, a new mark carries one.
func TestReviewOfASearchStoredWithoutReasons(t *testing.T) {
	repo := project(t)
	old := `{
  "version": 1,
  "id": "OLD",
  "model": "m",
  "inputs": {"for": [], "literal": [], "questions": [], "context": "c"},
  "served": [{"path": "a.md", "verdict": "governs"}, {"path": "b.md"}],
  "discarded": [],
  "created_at": "2026-11-30T10:00:00Z",
  "updated_at": "2026-11-30T10:00:00Z",
  "completed_at": null
}
`
	dir := filepath.Join(repo, store.Root, ".searches")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "OLD.json"), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}

	mustRun(t, repo, "review", "mark", "OLD", "b.md", "--verdict", "contradicts", "--reason", "allows what the change forbids")
	stdout := mustRun(t, repo, "review", "status", "OLD")
	status := decode[search.StatusReport](t, stdout)
	if got := status.Served["a.md"]; got != (search.StatusEntry{Verdict: "governs"}) {
		t.Errorf("old verdict = %+v, want governs with no reason", got)
	}
	if strings.Count(stdout, `"reason"`) != 1 {
		t.Errorf("status = %s, want a reason only on the new mark", stdout)
	}
	if got := status.Served["b.md"]; got != (search.StatusEntry{Verdict: "contradicts", Reason: "allows what the change forbids"}) {
		t.Errorf("new mark = %+v", got)
	}
}
