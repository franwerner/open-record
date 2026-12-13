package governance

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

// withoutSession is the environment with no Claude Code session id.
func withoutSession() []string {
	env := []string{}
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "CLAUDE_CODE_SESSION_ID=") {
			env = append(env, kv)
		}
	}
	return env
}

// Task 28 S17: impact only lists. Inside a Claude Code session neither mode
// — a record's neighbourhood or --files without a task — writes a grant, and
// its output is the same as outside one: no id, nothing else added.
func TestImpactGrantsNothingInASession(t *testing.T) {
	repo := impactFilesFixture(t)
	session := append(os.Environ(), "CLAUDE_CODE_SESSION_ID=session-28")
	cases := map[string][]string{
		"neighbourhood": {"impact", "decisions/api/uploads/size-limit.md"},
		"files":         {"impact", "--files", "src/api/handlers/upload.go"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			code, inSession, stderr := harness.RunWith(t, repo, session, args...)
			if code != harness.ExitOK {
				t.Fatalf("impact exited %d: %s %s", code, inSession, stderr)
			}
			if !strings.Contains(inSession, "decisions/") {
				t.Fatalf("impact listed no record, so this test means nothing: %s", inSession)
			}
			outside := harness.MustRunWith(t, repo, withoutSession(), args...)
			if inSession != outside {
				t.Errorf("output in a session differs from outside one:\n%s\n---\n%s", inSession, outside)
			}
			var top map[string]json.RawMessage
			if err := json.Unmarshal([]byte(inSession), &top); err != nil {
				t.Fatal(err)
			}
			if _, ok := top["id"]; ok {
				t.Errorf("an id in the output of an impact that grants nothing: %s", inSession)
			}
			if _, err := os.Stat(filepath.Join(repo, ".openrecord", ".grants")); !os.IsNotExist(err) {
				t.Errorf("impact wrote grants: %v", err)
			}
		})
	}
}

func TestImpactOutsideASessionStoresNothing(t *testing.T) {
	repo := impactFilesFixture(t)
	code, stdout, _ := harness.RunWith(t, repo, withoutSession(), "impact", "--files", "src/api/handlers/upload.go")
	var top map[string]json.RawMessage
	if code != harness.ExitOK || json.Unmarshal([]byte(stdout), &top) != nil {
		t.Fatalf("exit %d, output %s", code, stdout)
	}
	if _, ok := top["id"]; ok {
		t.Errorf("an id outside a session: %s", stdout)
	}
	if _, err := os.Stat(filepath.Join(repo, ".openrecord", ".grants")); !os.IsNotExist(err) {
		t.Errorf("grants written outside a session: %v", err)
	}
}

// End to end through the guard: a record an unranked impact listed stays
// unreadable to the session; the way to read it is a search whose review
// marks it governs.
func TestTheGuardReadsOnlyWhatASearchReviewMarked(t *testing.T) {
	repo := impactFilesFixture(t)
	env := harness.MergeEnv(harness.StubEmbeddings(t).Env, harness.StubJev(t, nil, 0.5),
		[]string{"CLAUDE_CODE_SESSION_ID=session-28"})
	read := func(session, record string) string {
		t.Helper()
		call := `{"hook_event_name":"PreToolUse","session_id":"` + session + `","tool_name":"Read","tool_input":{"file_path":"` +
			filepath.Join(repo, ".openrecord", record) + `"}}`
		code, stdout, stderr := harness.RunStdin(t, repo, call, "hook", "check")
		if code != harness.ExitOK {
			t.Fatalf("hook check exited %d: %s", code, stderr)
		}
		return harness.Decode[harness.HookDecision](t, stdout).HookSpecificOutput.PermissionDecision
	}

	listed := impactRecordSet(t, repo, "src/api/handlers/upload.go")
	harness.MustRunWith(t, repo, env, "impact", "--files", "src/api/handlers/upload.go")
	for _, record := range listed {
		if got := read("session-28", record); got != "deny" {
			t.Errorf("listed by impact %s: %s, want deny", record, got)
		}
	}

	stdout := harness.MustRunWith(t, repo, env, "search", "--for", "decisions/api",
		"--literal", "upload", "--question", "upload size", "--context", "a test")
	report := harness.Decode[harness.SearchOutput](t, stdout)
	marked := ""
	for _, served := range report.Records {
		for _, record := range listed {
			if served.Path == record && marked == "" {
				marked = record
			}
		}
	}
	if marked == "" {
		t.Fatalf("the search served none of impact's records %v: %s", listed, stdout)
	}
	harness.MustRunWith(t, repo, env, "review", "mark", report.ID, marked, "--verdict", "governs", "--reason", "marked governs by the test")

	if got := read("session-28", marked); got != "allow" {
		t.Errorf("marked governs %s: %s, want allow", marked, got)
	}
	for _, record := range listed {
		if record != marked {
			if got := read("session-28", record); got != "deny" {
				t.Errorf("listed by impact, never marked %s: %s, want deny", record, got)
			}
		}
	}
	if got := read("another-session", marked); got != "deny" {
		t.Errorf("another session reading %s: %s, want deny", marked, got)
	}
}
