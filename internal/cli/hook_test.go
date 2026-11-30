package cli

import (
	"os"
	"strings"
	"testing"

	"github.com/franwerner/open-record/internal/guard"
)

func assertDeny(t *testing.T, out guard.HookOutput, contains ...string) {
	t.Helper()
	if out.HookSpecificOutput.PermissionDecision != "deny" {
		t.Fatalf("decision = %q, want deny (reason: %q)", out.HookSpecificOutput.PermissionDecision, out.HookSpecificOutput.PermissionDecisionReason)
	}
	for _, text := range contains {
		if !strings.Contains(out.HookSpecificOutput.PermissionDecisionReason, text) {
			t.Errorf("reason does not mention %q: %q", text, out.HookSpecificOutput.PermissionDecisionReason)
		}
	}
}

// withHookStdin replaces os.Stdin for the duration of the test, so
// runHookCheck's own plumbing (reading stdin, parsing, writing the decision
// through env.WriteJSON) is exercised end to end, not just decideHook.
func withHookStdin(t *testing.T, content string) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.WriteString(content); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	original := os.Stdin
	os.Stdin = r
	t.Cleanup(func() { os.Stdin = original })
}

func TestRunHookCheckEndToEnd(t *testing.T) {
	repo := project(t)
	withHookStdin(t, `{"hook_event_name":"PreToolUse","tool_name":"Edit","tool_input":{"file_path":".openrecord/components.json"}}`)

	stdout := mustRun(t, repo, "hook", "check")
	out := decode[guard.HookOutput](t, stdout)
	assertDeny(t, out, "component add")
}

func TestRunHookCheckFailsLoudOnMalformedStdin(t *testing.T) {
	repo := project(t)
	withHookStdin(t, `this is not json`)

	code, _, stderr := runIn(t, repo, "hook", "check")
	if code == exitOK {
		t.Fatalf("malformed stdin was accepted: %s", stderr)
	}
	result := decode[hookErrorEnvelope](t, stderr)
	if result.Code == "" {
		t.Errorf("failure carries no code: %q", stderr)
	}
}

func TestRunHookCheckRejectsArguments(t *testing.T) {
	repo := project(t)
	withHookStdin(t, `{}`)
	code, _, _ := runIn(t, repo, "hook", "check", "extra")
	if code == exitOK {
		t.Error("`hook check` with a stray argument was accepted")
	}
}

// hookErrorEnvelope is the finding shape WriteFailure emits, declared
// locally rather than imported — the same convention the e2e harness uses
// for every other command's output.
type hookErrorEnvelope struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
