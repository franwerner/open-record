package harness

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// RunStdin drives the built binary with stdin set to content, the way
// Claude Code's PreToolUse hook actually calls `openrecord hook check`.
// Run/RunWith have no stdin of their own, which every
// other command here never needs.
func RunStdin(t *testing.T, repo, content string, args ...string) (int, string, string) {
	t.Helper()
	command := exec.Command(Binary, append([]string{"--repo", repo}, args...)...) //nolint:gosec // G204: runs the binary this harness built, with the test's arguments
	command.Stdin = strings.NewReader(content)
	var stdout, stderr strings.Builder
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	code := 0
	if exit, ok := err.(*exec.ExitError); ok {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatalf("running %v: %v", args, err)
	}
	return code, stdout.String(), stderr.String()
}

// HookCall is the PreToolUse payload shape this suite sends — the fields
// `openrecord hook check` reads, declared locally rather than imported for
// the same reason every other harness shape is.
type HookCall struct {
	HookEventName string `json:"hook_event_name"`
	ToolName      string `json:"tool_name"`
	ToolInput     any    `json:"tool_input"`
}

type HookDecision struct {
	HookSpecificOutput struct {
		HookEventName            string `json:"hookEventName"`
		PermissionDecision       string `json:"permissionDecision"`
		PermissionDecisionReason string `json:"permissionDecisionReason"`
	} `json:"hookSpecificOutput"`
}

func HookCheck(t *testing.T, repo, toolName string, toolInput any) (int, HookDecision, string) {
	t.Helper()
	raw, err := json.Marshal(HookCall{HookEventName: "PreToolUse", ToolName: toolName, ToolInput: toolInput})
	if err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := RunStdin(t, repo, string(raw), "hook", "check")
	if code != ExitOK {
		return code, HookDecision{}, stderr
	}
	return code, Decode[HookDecision](t, stdout), stderr
}

func SettingsPath(repo string) string {
	return filepath.Join(repo, ".claude", "settings.json")
}
