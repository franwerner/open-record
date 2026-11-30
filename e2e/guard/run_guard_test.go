package guard

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

func TestRunGuardActionAndFinish(t *testing.T) {
	repo := harness.ExecFixture(t)
	call, _ := json.Marshal(harness.HookCall{
		HookEventName: "PreToolUse", ToolName: "Write",
		ToolInput: map[string]string{"file_path": filepath.Join(repo, "src", "api", "x.go")},
	})

	for _, args := range [][]string{{"run", "guard", "action"}, {"hook", "check"}} {
		code, stdout, stderr := harness.RunStdin(t, repo, string(call), args...)
		if code != harness.ExitOK {
			t.Fatalf("%v exited %d: %s", args, code, stderr)
		}
		if got := harness.Decode[harness.HookDecision](t, stdout); got.HookSpecificOutput.PermissionDecision != "deny" {
			t.Errorf("%v: decision = %q, want deny (no task open)", args, got.HookSpecificOutput.PermissionDecision)
		}
	}

	r := harness.StartedRun(t, repo)
	for _, args := range [][]string{{"run", "guard", "finish"}, {"hook", "stop"}} {
		code, stdout, stderr := harness.RunStdin(t, repo, `{"hook_event_name":"Stop","stop_hook_active":false}`, args...)
		if code != harness.ExitOK {
			t.Fatalf("%v exited %d: %s", args, code, stderr)
		}
		if got := harness.Decode[stopDecision](t, stdout); got.Decision != "block" || !strings.Contains(got.Reason, r.ID) {
			t.Errorf("%v = %+v, want a block naming run %s", args, got, r.ID)
		}
	}
}

func TestProtectInstallsTheRunGuardAndReplacesTheOldHooks(t *testing.T) {
	repo := harness.Project(t)
	old := `{"hooks":{"PreToolUse":[{"matcher":"*","hooks":[{"type":"command","command":"openrecord hook check","timeout":10}]}],` +
		`"Stop":[{"hooks":[{"type":"command","command":"openrecord hook stop","timeout":10}]}]}}`
	if err := os.MkdirAll(filepath.Join(repo, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(harness.SettingsPath(repo), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	harness.MustRun(t, repo, "protect")
	raw, err := os.ReadFile(harness.SettingsPath(repo))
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
			t.Errorf("settings.json still calls %s; protect replaces the old hooks:\n%s", gone, text)
		}
	}
}

// Option A (issue 19, pending 1): Claude Code does not load the project's
// settings when a session starts in a subdirectory, so protect also writes
// the user's: the run guard hooks and an absolute Edit deny on every
// .openrecord/ — never the sandbox, which would apply to every project.
func TestProtectAlsoInstallsTheUserLevelGuard(t *testing.T) {
	repo := harness.Project(t)
	userSettings := filepath.Join(harness.UserConfig, "settings.json")
	_ = os.Remove(userSettings)
	if err := os.MkdirAll(harness.UserConfig, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(userSettings, []byte(`{"theme":"dark","hooks":{"Stop":[{"hooks":[{"type":"command","command":"say done"}]}]}}`), 0o644); err != nil {
		t.Fatal(err)
	}

	harness.MustRun(t, repo, "protect")
	first, err := os.ReadFile(userSettings)
	if err != nil {
		t.Fatal(err)
	}
	text := string(first)
	for _, want := range []string{
		`"Edit(//**/.openrecord/**)"`, `"openrecord run guard action"`, `"openrecord run guard finish"`,
		`"openrecord run guard start"`, `"theme": "dark"`, `"say done"`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("user settings lack %s:\n%s", want, text)
		}
	}
	for _, unwanted := range []string{`"sandbox"`, `"Edit(/.claude/**)"`} {
		if strings.Contains(text, unwanted) {
			t.Errorf("user settings carry %s, which would reach every project:\n%s", unwanted, text)
		}
	}

	harness.MustRun(t, repo, "protect")
	if again, _ := os.ReadFile(userSettings); string(again) != text {
		t.Errorf("a second protect changed the user settings")
	}
}
