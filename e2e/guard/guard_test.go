// The Claude-Code-only write guard (task 03):
// `openrecord hook check` decides a PreToolUse tool call's allow/deny, and
// `openrecord protect` merges the permissions, sandbox
// and PreToolUse hook configuration into the project's .claude/settings.json.
// The decision logic itself is unit-tested in internal/cli (hook_test.go,
// guard_test.go); this proves the same behaviour against the built binary,
// the way e2e/records/integrity_test.go does for JSON integrity.
package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

func TestGuardHookCheck(t *testing.T) {
	t.Run("Edit on components.json is denied, pointing at component add/remove", func(t *testing.T) {
		repo := harness.Project(t)
		code, decision, stderr := harness.HookCheck(t, repo, "Edit", map[string]string{"file_path": filepath.Join(repo, ".openrecord", "components.json")})
		if code != harness.ExitOK {
			t.Fatalf("hook check failed: %s", stderr)
		}
		if decision.HookSpecificOutput.PermissionDecision != "deny" {
			t.Fatalf("decision = %q, want deny", decision.HookSpecificOutput.PermissionDecision)
		}
		reason := decision.HookSpecificOutput.PermissionDecisionReason
		if !strings.Contains(reason, "component add") || !strings.Contains(reason, "component remove") {
			t.Errorf("reason does not suggest component add/remove: %q", reason)
		}
	})

	t.Run("Write on a record path under decisions/ is denied, pointing at record write/edit", func(t *testing.T) {
		repo := harness.Project(t)
		target := filepath.Join(repo, ".openrecord", "decisions", "api", "runtime", "error-translation.md")
		code, decision, stderr := harness.HookCheck(t, repo, "Write", map[string]string{"file_path": target})
		if code != harness.ExitOK {
			t.Fatalf("hook check failed: %s", stderr)
		}
		if decision.HookSpecificOutput.PermissionDecision != "deny" {
			t.Fatalf("decision = %q, want deny", decision.HookSpecificOutput.PermissionDecision)
		}
		reason := decision.HookSpecificOutput.PermissionDecisionReason
		if !strings.Contains(reason, "record write") || !strings.Contains(reason, "record edit") {
			t.Errorf("reason does not suggest record write/edit: %q", reason)
		}
	})

	t.Run("Write on a record path under specs/ is denied, pointing at record write/edit", func(t *testing.T) {
		repo := harness.Project(t)
		target := filepath.Join(repo, ".openrecord", "specs", "flow", "place-an-order.md")
		code, decision, stderr := harness.HookCheck(t, repo, "Write", map[string]string{"file_path": target})
		if code != harness.ExitOK {
			t.Fatalf("hook check failed: %s", stderr)
		}
		if decision.HookSpecificOutput.PermissionDecision != "deny" {
			t.Fatalf("decision = %q, want deny", decision.HookSpecificOutput.PermissionDecision)
		}
		reason := decision.HookSpecificOutput.PermissionDecisionReason
		if !strings.Contains(reason, "record write") || !strings.Contains(reason, "record edit") {
			t.Errorf("reason does not suggest record write/edit: %q", reason)
		}
	})

	t.Run("Edit on .claude/settings.json is denied", func(t *testing.T) {
		repo := harness.Project(t)
		code, decision, stderr := harness.HookCheck(t, repo, "Edit", map[string]string{"file_path": filepath.Join(repo, ".claude", "settings.json")})
		if code != harness.ExitOK {
			t.Fatalf("hook check failed: %s", stderr)
		}
		if decision.HookSpecificOutput.PermissionDecision != "deny" {
			t.Fatalf("decision = %q, want deny", decision.HookSpecificOutput.PermissionDecision)
		}
	})

	// An ordinary source file is code: editing it needs a task in progress
	// (issue 19) — see run_guarantees_test.go for both sides of that rule.
	t.Run("Edit on an ordinary source file with no task in progress is denied", func(t *testing.T) {
		repo := harness.Project(t)
		code, decision, stderr := harness.HookCheck(t, repo, "Edit", map[string]string{"file_path": filepath.Join(repo, "src", "x.go")})
		if code != harness.ExitOK {
			t.Fatalf("hook check failed: %s", stderr)
		}
		if decision.HookSpecificOutput.PermissionDecision != "deny" {
			t.Fatalf("decision = %q, want deny", decision.HookSpecificOutput.PermissionDecision)
		}
	})

	t.Run("Read on any path is always allowed", func(t *testing.T) {
		repo := harness.Project(t)
		for _, path := range []string{
			filepath.Join(repo, ".openrecord", "components.json"),
			filepath.Join(repo, "src", "x.go"),
		} {
			code, decision, stderr := harness.HookCheck(t, repo, "Read", map[string]string{"file_path": path})
			if code != harness.ExitOK {
				t.Fatalf("hook check failed: %s", stderr)
			}
			if decision.HookSpecificOutput.PermissionDecision != "allow" {
				t.Errorf("Read on %s: decision = %q, want allow", path, decision.HookSpecificOutput.PermissionDecision)
			}
		}
	})

	t.Run("Bash sed -i against components.json is denied with an explanation", func(t *testing.T) {
		repo := harness.Project(t)
		code, decision, stderr := harness.HookCheck(t, repo, "Bash", map[string]string{"command": `sed -i 's/a/b/' .openrecord/components.json`})
		if code != harness.ExitOK {
			t.Fatalf("hook check failed: %s", stderr)
		}
		if decision.HookSpecificOutput.PermissionDecision != "deny" {
			t.Fatalf("decision = %q, want deny", decision.HookSpecificOutput.PermissionDecision)
		}
		if strings.TrimSpace(decision.HookSpecificOutput.PermissionDecisionReason) == "" {
			t.Error("a Bash deny carries no explanation")
		}
	})

	t.Run("Bash sed -i against .claude/settings.json is denied with an explanation", func(t *testing.T) {
		repo := harness.Project(t)
		code, decision, stderr := harness.HookCheck(t, repo, "Bash", map[string]string{"command": `sed -i 's/x/y/' .claude/settings.json`})
		if code != harness.ExitOK {
			t.Fatalf("hook check failed: %s", stderr)
		}
		if decision.HookSpecificOutput.PermissionDecision != "deny" {
			t.Fatalf("decision = %q, want deny", decision.HookSpecificOutput.PermissionDecision)
		}
		if strings.TrimSpace(decision.HookSpecificOutput.PermissionDecisionReason) == "" {
			t.Error("a Bash deny carries no explanation")
		}
	})

	t.Run("Bash chained command hiding a store write behind an allowed openrecord call is denied", func(t *testing.T) {
		repo := harness.Project(t)
		code, decision, stderr := harness.HookCheck(t, repo, "Bash", map[string]string{
			"command": `openrecord status && sed -i 's/a/b/' .openrecord/components.json`,
		})
		if code != harness.ExitOK {
			t.Fatalf("hook check failed: %s", stderr)
		}
		if decision.HookSpecificOutput.PermissionDecision != "deny" {
			t.Fatalf("decision = %q, want deny", decision.HookSpecificOutput.PermissionDecision)
		}
	})

	t.Run("Bash chained command with no write pattern anywhere is still allowed", func(t *testing.T) {
		repo := harness.Project(t)
		code, decision, stderr := harness.HookCheck(t, repo, "Bash", map[string]string{"command": `openrecord status && cat foo`})
		if code != harness.ExitOK {
			t.Fatalf("hook check failed: %s", stderr)
		}
		if decision.HookSpecificOutput.PermissionDecision != "allow" {
			t.Fatalf("decision = %q, want allow", decision.HookSpecificOutput.PermissionDecision)
		}
	})

	t.Run("Bash openrecord record write is allowed", func(t *testing.T) {
		repo := harness.Project(t)
		code, decision, stderr := harness.HookCheck(t, repo, "Bash", map[string]string{
			"command": `openrecord record write decisions/api/runtime/x.md --title t --description d --status accepted --body-file b.md`,
		})
		if code != harness.ExitOK {
			t.Fatalf("hook check failed: %s", stderr)
		}
		if decision.HookSpecificOutput.PermissionDecision != "allow" {
			t.Fatalf("decision = %q, want allow", decision.HookSpecificOutput.PermissionDecision)
		}
	})

	t.Run("Bash cat against components.json is allowed", func(t *testing.T) {
		repo := harness.Project(t)
		code, decision, stderr := harness.HookCheck(t, repo, "Bash", map[string]string{"command": "cat .openrecord/components.json"})
		if code != harness.ExitOK {
			t.Fatalf("hook check failed: %s", stderr)
		}
		if decision.HookSpecificOutput.PermissionDecision != "allow" {
			t.Fatalf("decision = %q, want allow", decision.HookSpecificOutput.PermissionDecision)
		}
	})

	t.Run("malformed stdin fails loud, not open", func(t *testing.T) {
		repo := harness.Project(t)
		code, _, stderr := harness.RunStdin(t, repo, "this is not json", "hook", "check")
		if code == harness.ExitOK {
			t.Fatalf("malformed stdin was accepted: %s", stderr)
		}
		if strings.TrimSpace(stderr) == "" {
			t.Error("a malformed-stdin failure printed nothing")
		}
	})
}

// --- protect ---

// guardSettings is the subset of .claude/settings.json this suite inspects,
// declared locally for the usual reason: a test sharing the producer's
// struct cannot notice a field being renamed.
type guardSettings struct {
	UnrelatedTopLevelKey string `json:"unrelatedTopLevelKey"`
	Permissions          struct {
		Deny []string `json:"deny"`
	} `json:"permissions"`
	Sandbox struct {
		Enabled                  bool     `json:"enabled"`
		FailIfUnavailable        bool     `json:"failIfUnavailable"`
		AllowUnsandboxedCommands bool     `json:"allowUnsandboxedCommands"`
		ExcludedCommands         []string `json:"excludedCommands"`
		Filesystem               struct {
			DenyWrite []string `json:"denyWrite"`
		} `json:"filesystem"`
	} `json:"sandbox"`
	Hooks struct {
		PreToolUse []struct {
			Matcher string `json:"matcher"`
			Hooks   []struct {
				Type    string `json:"type"`
				Command string `json:"command"`
			} `json:"hooks"`
		} `json:"PreToolUse"`
	} `json:"hooks"`
}

func hasString(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

func hookCommandsOf(settings guardSettings) []string {
	var commands []string
	for _, entry := range settings.Hooks.PreToolUse {
		for _, handler := range entry.Hooks {
			commands = append(commands, handler.Command)
		}
	}
	return commands
}

func TestProtectOnAFreshSettingsFile(t *testing.T) {
	repo := harness.Project(t)
	harness.MustRun(t, repo, "protect")

	raw, err := os.ReadFile(harness.SettingsPath(repo))
	if err != nil {
		t.Fatalf("settings.json was not written: %v", err)
	}
	settings := harness.Decode[guardSettings](t, string(raw))

	if !hasString(settings.Permissions.Deny, "Edit(/.openrecord/**)") {
		t.Errorf("permissions.deny = %v, missing Edit(/.openrecord/**)", settings.Permissions.Deny)
	}
	if !hasString(settings.Permissions.Deny, "Edit(/.claude/**)") {
		t.Errorf("permissions.deny = %v, missing Edit(/.claude/**)", settings.Permissions.Deny)
	}
	if !settings.Sandbox.Enabled {
		t.Error("sandbox.enabled = false, want true")
	}
	if !settings.Sandbox.FailIfUnavailable {
		t.Error("sandbox.failIfUnavailable = false, want true")
	}
	if settings.Sandbox.AllowUnsandboxedCommands {
		t.Error("sandbox.allowUnsandboxedCommands = true, want false")
	}
	if !hasString(settings.Sandbox.ExcludedCommands, "openrecord *") {
		t.Errorf("sandbox.excludedCommands = %v, missing `openrecord *`", settings.Sandbox.ExcludedCommands)
	}
	for _, command := range settings.Sandbox.ExcludedCommands {
		if command != "openrecord *" {
			t.Errorf("sandbox.excludedCommands contains %q, wider than the binary and its arguments", command)
		}
	}
	if !hasString(settings.Sandbox.Filesystem.DenyWrite, ".openrecord/**") {
		t.Errorf("sandbox.filesystem.denyWrite = %v, missing .openrecord/**", settings.Sandbox.Filesystem.DenyWrite)
	}
	if !hasString(settings.Sandbox.Filesystem.DenyWrite, ".claude/**") {
		t.Errorf("sandbox.filesystem.denyWrite = %v, missing .claude/**", settings.Sandbox.Filesystem.DenyWrite)
	}
	if !hasString(hookCommandsOf(settings), "openrecord run guard action") {
		t.Errorf("hooks.PreToolUse = %+v, missing an entry calling `openrecord run guard action`", settings.Hooks.PreToolUse)
	}
}

func TestProtectPreservesExistingSettings(t *testing.T) {
	repo := harness.Project(t)
	full := harness.SettingsPath(repo)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	preexisting := `{
  "unrelatedTopLevelKey": "keep me",
  "permissions": { "deny": ["Bash(curl *)"] }
}
`
	if err := os.WriteFile(full, []byte(preexisting), 0o644); err != nil {
		t.Fatal(err)
	}

	harness.MustRun(t, repo, "protect")

	raw, err := os.ReadFile(full)
	if err != nil {
		t.Fatal(err)
	}
	settings := harness.Decode[guardSettings](t, string(raw))
	if settings.UnrelatedTopLevelKey != "keep me" {
		t.Errorf("unrelatedTopLevelKey = %q, want it preserved", settings.UnrelatedTopLevelKey)
	}
	if !hasString(settings.Permissions.Deny, "Bash(curl *)") {
		t.Errorf("permissions.deny = %v, lost the pre-existing unrelated entry", settings.Permissions.Deny)
	}
	if !hasString(settings.Permissions.Deny, "Edit(/.openrecord/**)") {
		t.Errorf("permissions.deny = %v, did not gain the guard's own rule", settings.Permissions.Deny)
	}
}

func TestProtectEmitTwiceIsByteIdentical(t *testing.T) {
	repo := harness.Project(t)
	full := harness.SettingsPath(repo)

	harness.MustRun(t, repo, "protect")
	first, err := os.ReadFile(full)
	if err != nil {
		t.Fatal(err)
	}

	harness.MustRun(t, repo, "protect")
	second, err := os.ReadFile(full)
	if err != nil {
		t.Fatal(err)
	}

	if string(first) != string(second) {
		t.Errorf("a second protect was not byte-identical:\nfirst:  %s\nsecond: %s", first, second)
	}
}
