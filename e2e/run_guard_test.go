package e2e

// The Claude Code hooks are the run's own guard: `run guard action` (was
// `hook check`) and `run guard finish` (was `hook stop`). The old names
// keep working as aliases, and --guard rewrites an install that still
// calls them.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunGuardActionAndFinish(t *testing.T) {
	repo := execFixture(t)
	call, _ := json.Marshal(hookCall{HookEventName: "PreToolUse", ToolName: "Write",
		ToolInput: map[string]string{"file_path": filepath.Join(repo, "src", "api", "x.go")}})

	for _, args := range [][]string{{"run", "guard", "action"}, {"hook", "check"}} {
		code, stdout, stderr := runStdin(t, repo, string(call), args...)
		if code != exitOK {
			t.Fatalf("%v exited %d: %s", args, code, stderr)
		}
		if got := decode[hookDecision](t, stdout); got.HookSpecificOutput.PermissionDecision != "deny" {
			t.Errorf("%v: decision = %q, want deny (no task open)", args, got.HookSpecificOutput.PermissionDecision)
		}
	}

	r := startedRun(t, repo)
	for _, args := range [][]string{{"run", "guard", "finish"}, {"hook", "stop"}} {
		code, stdout, stderr := runStdin(t, repo, `{"hook_event_name":"Stop","stop_hook_active":false}`, args...)
		if code != exitOK {
			t.Fatalf("%v exited %d: %s", args, code, stderr)
		}
		if got := decode[stopDecision](t, stdout); got.Decision != "block" || !strings.Contains(got.Reason, r.ID) {
			t.Errorf("%v = %+v, want a block naming run %s", args, got, r.ID)
		}
	}
}

func TestSkillsGuardInstallsTheRunGuardAndReplacesTheOldHooks(t *testing.T) {
	repo := project(t)
	old := `{"hooks":{"PreToolUse":[{"matcher":"*","hooks":[{"type":"command","command":"openrecord hook check","timeout":10}]}],` +
		`"Stop":[{"hooks":[{"type":"command","command":"openrecord hook stop","timeout":10}]}]}}`
	if err := os.MkdirAll(filepath.Join(repo, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settingsPath(repo), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	mustRun(t, repo, "skills", "--emit", filepath.Join(t.TempDir(), "skills"), "--guard")
	raw, err := os.ReadFile(settingsPath(repo))
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, want := range []string{`"openrecord run guard action"`, `"openrecord run guard finish"`} {
		if strings.Count(text, want) != 1 {
			t.Errorf("settings.json should call %s exactly once:\n%s", want, text)
		}
	}
	for _, gone := range []string{`"openrecord hook check"`, `"openrecord hook stop"`} {
		if strings.Contains(text, gone) {
			t.Errorf("settings.json still calls %s; --guard replaces the old hooks:\n%s", gone, text)
		}
	}
}
