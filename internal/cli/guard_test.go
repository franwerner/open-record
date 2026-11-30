package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/guard"
)

// --- protect, through the CLI ---

func TestProtectWritesSettingsJSON(t *testing.T) {
	repo := project(t)
	report := decode[guard.ProtectReport](t, mustRun(t, repo, "protect"))

	if report.Guard.SettingsPath != guard.SettingsPath {
		t.Errorf("settings_path = %q, want %q", report.Guard.SettingsPath, guard.SettingsPath)
	}

	raw, err := os.ReadFile(filepath.Join(repo, guard.SettingsPath))
	if err != nil {
		t.Fatalf("settings.json was not written: %v", err)
	}
	var settings map[string]any
	if err := json.Unmarshal(raw, &settings); err != nil {
		t.Fatalf("settings.json is not valid JSON: %v", err)
	}
	if settings["sandbox"] == nil {
		t.Error("settings.json has no sandbox block")
	}
}

func TestProtectIsByteIdenticalOnASecondRun(t *testing.T) {
	repo := project(t)
	mustRun(t, repo, "protect")

	first, err := os.ReadFile(filepath.Join(repo, guard.SettingsPath))
	if err != nil {
		t.Fatal(err)
	}

	mustRun(t, repo, "protect")
	second, err := os.ReadFile(filepath.Join(repo, guard.SettingsPath))
	if err != nil {
		t.Fatal(err)
	}

	if string(first) != string(second) {
		t.Errorf("a second protect was not byte-identical:\nfirst:  %s\nsecond: %s", first, second)
	}
}

func TestProtectPreservesAPreexistingUnrelatedSetting(t *testing.T) {
	repo := project(t)
	settingsPath := filepath.Join(repo, guard.SettingsPath)
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o755); err != nil {
		t.Fatal(err)
	}
	preexisting := `{"someOtherTool": {"flag": true}, "permissions": {"deny": ["Bash(curl *)"]}}` + "\n"
	if err := os.WriteFile(settingsPath, []byte(preexisting), 0o644); err != nil {
		t.Fatal(err)
	}

	mustRun(t, repo, "protect")

	raw, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	var settings map[string]any
	if err := json.Unmarshal(raw, &settings); err != nil {
		t.Fatal(err)
	}
	if settings["someOtherTool"] == nil {
		t.Error("a pre-existing unrelated top-level key was lost")
	}
	deny := settings["permissions"].(map[string]any)["deny"].([]any)
	if !guardStringSliceHas(deny, "Bash(curl *)") {
		t.Errorf("permissions.deny = %v, lost the pre-existing unrelated entry", deny)
	}
}

func TestProtectFailsOnMalformedSettingsJSON(t *testing.T) {
	repo := project(t)
	settingsPath := filepath.Join(repo, guard.SettingsPath)
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o755); err != nil {
		t.Fatal(err)
	}
	broken := []byte("{ not valid json")
	if err := os.WriteFile(settingsPath, broken, 0o644); err != nil {
		t.Fatal(err)
	}

	if code, _, _ := runIn(t, repo, "protect"); code == exitOK {
		t.Fatal("protect accepted a malformed settings.json")
	}

	after, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(broken) {
		t.Error("a failed protect changed the malformed settings.json's bytes")
	}
}

// protect takes no flags: the --dry-run --guard had is refused, and
// nothing is written.
func TestProtectRefusesDryRunAndWritesNothing(t *testing.T) {
	repo := project(t)
	code, _, stderr := runIn(t, repo, "protect", "--dry-run")
	if code == exitOK {
		t.Fatal("protect accepted --dry-run")
	}
	if result := decode[finding.Finding](t, stderr); result.Code != finding.CodeUsage {
		t.Errorf("code = %q, want %q", result.Code, finding.CodeUsage)
	}
	if _, err := os.Stat(filepath.Join(repo, guard.SettingsPath)); err == nil {
		t.Error("a refused protect wrote settings.json anyway")
	}
}

func TestDeployNeverTouchesSettingsJSON(t *testing.T) {
	repo := project(t)
	mustRun(t, repo, "deploy", filepath.Join(t.TempDir(), "claude"))

	if _, err := os.Stat(filepath.Join(repo, guard.SettingsPath)); err == nil {
		t.Error("deploy wrote settings.json")
	}
}

func guardStringSliceHas(list []any, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}
