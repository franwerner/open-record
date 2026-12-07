package governance

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

// Task 27: inside a Claude Code session, impact --files stores the query as
// a grant of the records it returned and prints its id; outside a session it
// stores nothing and its output carries no id.
func TestImpactFilesGrantsItsRecordsToTheSession(t *testing.T) {
	repo := impactFilesFixture(t)
	env := append(os.Environ(), "CLAUDE_CODE_SESSION_ID=session-27")
	code, stdout, stderr := harness.RunWith(t, repo, env, "impact", "--files", "src/api/handlers/upload.go")
	if code != harness.ExitOK {
		t.Fatalf("impact exited %d: %s %s", code, stdout, stderr)
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(stdout), &out); err != nil || out.ID == "" {
		t.Fatalf("want an id in the output, got %q (%v)", stdout, err)
	}
	grant, err := os.ReadFile(filepath.Join(repo, ".openrecord", ".grants", "session-27", "impact-"+out.ID+".json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"decisions/root/structure/go.md", "decisions/api/uploads/size-limit.md", "src/api/handlers/upload.go"} {
		if !strings.Contains(string(grant), want) {
			t.Errorf("grant lacks %s:\n%s", want, grant)
		}
	}
}

func TestImpactOutsideASessionStoresNothing(t *testing.T) {
	repo := impactFilesFixture(t)
	env := []string{}
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "CLAUDE_CODE_SESSION_ID=") {
			env = append(env, kv)
		}
	}
	code, stdout, _ := harness.RunWith(t, repo, env, "impact", "--files", "src/api/handlers/upload.go")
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

// End to end: what impact handed to a session is what the guard lets that
// session read, and nothing else.
func TestTheGuardReadsWhatImpactGranted(t *testing.T) {
	repo := impactFilesFixture(t)
	env := append(os.Environ(), "CLAUDE_CODE_SESSION_ID=session-27")
	if code, stdout, stderr := harness.RunWith(t, repo, env, "impact", "--files", "src/api/handlers/upload.go"); code != harness.ExitOK {
		t.Fatalf("impact exited %d: %s %s", code, stdout, stderr)
	}
	read := func(session, record string) string {
		call := `{"hook_event_name":"PreToolUse","session_id":"` + session + `","tool_name":"Read","tool_input":{"file_path":"` +
			filepath.Join(repo, ".openrecord", record) + `"}}`
		code, stdout, stderr := harness.RunStdin(t, repo, call, "hook", "check")
		if code != harness.ExitOK {
			t.Fatalf("hook check exited %d: %s", code, stderr)
		}
		return harness.Decode[harness.HookDecision](t, stdout).HookSpecificOutput.PermissionDecision
	}
	if got := read("session-27", "decisions/api/uploads/size-limit.md"); got != "allow" {
		t.Errorf("a record impact returned: %s, want allow", got)
	}
	if got := read("another-session", "decisions/api/uploads/size-limit.md"); got != "deny" {
		t.Errorf("another session: %s, want deny", got)
	}
}
