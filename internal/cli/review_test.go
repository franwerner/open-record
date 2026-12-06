package cli

import (
	"strings"
	"testing"
	"time"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/search"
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
		stdout := mustRun(t, repo, "review", "mark", s.ID, path, "--verdict", verdict)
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

	code, _, stderr := runIn(t, repo, "review", "mark", s.ID, "a.md", "--verdict", "maybe")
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

	mustRun(t, repo, "review", "mark", s.ID, "a.md", "--verdict", "governs")
	if code, _, _ := runIn(t, repo, "review", "status", s.ID); code == exitOK {
		t.Error("status exited 0 while one served record still lacks a verdict")
	}

	mustRun(t, repo, "review", "mark", s.ID, "b.md", "--verdict", "unrelated")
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
	stdout := mustRun(t, repo, "review", "mark", s.ID, "a.md", "--verdict", "contradicts")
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
