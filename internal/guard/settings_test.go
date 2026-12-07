package guard

import (
	"encoding/json"
	"testing"
)

func TestGuardMergeIntoEmptySettings(t *testing.T) {
	settings := map[string]any{}
	changes, err := applyGuard(settings)
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range changes {
		if change.Action != ChangeCreated {
			t.Errorf("%s: action = %s, want created on an empty document", change.Path, change.Action)
		}
	}

	permissions := settings["permissions"].(map[string]any)
	deny := permissions["deny"].([]any)
	if !guardStringSliceHas(deny, "Edit(/.openrecord/**)") || !guardStringSliceHas(deny, "Edit(/.claude/**)") {
		t.Errorf("permissions.deny = %v, missing one of the two Edit rules", deny)
	}

	sandbox := settings["sandbox"].(map[string]any)
	if sandbox["enabled"] != true {
		t.Errorf("sandbox.enabled = %v, want true", sandbox["enabled"])
	}
	if sandbox["failIfUnavailable"] != true {
		t.Errorf("sandbox.failIfUnavailable = %v, want true", sandbox["failIfUnavailable"])
	}
	if sandbox["allowUnsandboxedCommands"] != false {
		t.Errorf("sandbox.allowUnsandboxedCommands = %v, want false", sandbox["allowUnsandboxedCommands"])
	}
	excluded := sandbox["excludedCommands"].([]any)
	if !guardStringSliceHas(excluded, "openrecord *") {
		t.Errorf("sandbox.excludedCommands = %v, want it to include exactly \"openrecord *\"", excluded)
	}
	for _, command := range excluded {
		if command != "openrecord *" {
			t.Errorf("sandbox.excludedCommands contains %q, which is wider than the binary and its arguments", command)
		}
	}
	filesystem := sandbox["filesystem"].(map[string]any)
	denyWrite := filesystem["denyWrite"].([]any)
	if !guardStringSliceHas(denyWrite, ".openrecord/**") {
		t.Errorf("sandbox.filesystem.denyWrite = %v, missing .openrecord/**", denyWrite)
	}
	if !guardStringSliceHas(denyWrite, ".claude/**") {
		t.Errorf("sandbox.filesystem.denyWrite = %v, missing .claude/** — a sandboxed Bash write against "+
			".claude/settings.json would otherwise go unblocked", denyWrite)
	}

	hooks := settings["hooks"].(map[string]any)
	preToolUse := hooks["PreToolUse"].([]any)
	if len(preToolUse) != 1 {
		t.Fatalf("hooks.PreToolUse has %d entries, want 1", len(preToolUse))
	}
	entry := preToolUse[0].(map[string]any)
	handlers := entry["hooks"].([]any)
	handler := handlers[0].(map[string]any)
	if handler["command"] != "openrecord run guard action" {
		t.Errorf("hook command = %v, want \"openrecord run guard action\"", handler["command"])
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

func TestGuardMergeIsIdempotent(t *testing.T) {
	settings := map[string]any{}
	if _, err := applyGuard(settings); err != nil {
		t.Fatal(err)
	}
	before, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}

	changes, err := applyGuard(settings)
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range changes {
		if change.Action != ChangeUnchanged {
			t.Errorf("%s: action = %s on a second merge, want unchanged", change.Path, change.Action)
		}
	}

	after, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Errorf("a second merge changed the document:\nbefore: %s\nafter:  %s", before, after)
	}
}

func TestGuardPreservesUnrelatedKeysAndArrayEntries(t *testing.T) {
	settings := map[string]any{
		"unrelatedTopLevelKey": "keep me",
		"permissions": map[string]any{
			"deny": []any{"Bash(rm -rf /)"},
		},
	}
	if _, err := applyGuard(settings); err != nil {
		t.Fatal(err)
	}

	if settings["unrelatedTopLevelKey"] != "keep me" {
		t.Errorf("an unrelated top-level key was lost: %v", settings["unrelatedTopLevelKey"])
	}
	deny := settings["permissions"].(map[string]any)["deny"].([]any)
	if !guardStringSliceHas(deny, "Bash(rm -rf /)") {
		t.Errorf("permissions.deny = %v, lost the pre-existing unrelated entry", deny)
	}
	if !guardStringSliceHas(deny, "Edit(/.openrecord/**)") {
		t.Errorf("permissions.deny = %v, did not gain the guard's own rule", deny)
	}
}

func TestGuardRejectsAWrongShapeInExistingSettings(t *testing.T) {
	settings := map[string]any{
		"permissions": map[string]any{
			"deny": "not an array",
		},
	}
	if _, err := applyGuard(settings); err == nil {
		t.Fatal("a malformed permissions.deny was silently accepted")
	}
}

func TestGuardCorrectsAConflictingSandboxBoolean(t *testing.T) {
	settings := map[string]any{
		"sandbox": map[string]any{"enabled": false},
	}
	changes, err := applyGuard(settings)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, change := range changes {
		if change.Path == "sandbox.enabled" {
			found = true
			if change.Action != ChangeUpdated {
				t.Errorf("sandbox.enabled action = %s, want updated", change.Action)
			}
		}
	}
	if !found {
		t.Fatal("no change reported for sandbox.enabled")
	}
	if settings["sandbox"].(map[string]any)["enabled"] != true {
		t.Error("sandbox.enabled was not corrected to true")
	}
}

func TestGuardInstallsTheStopHookOnce(t *testing.T) {
	settings := map[string]any{}
	if _, err := applyGuard(settings); err != nil {
		t.Fatal(err)
	}
	if _, err := applyGuard(settings); err != nil {
		t.Fatal(err)
	}
	hooks := settings["hooks"].(map[string]any)
	stop, ok := hooks["Stop"].([]any)
	if !ok || len(stop) != 1 {
		t.Fatalf("hooks.Stop = %#v, want exactly one entry after two merges", hooks["Stop"])
	}
	entry := stop[0].(map[string]any)
	if _, hasMatcher := entry["matcher"]; hasMatcher {
		t.Errorf("hooks.Stop entry has a matcher; Stop takes none: %#v", entry)
	}
	handler := entry["hooks"].([]any)[0].(map[string]any)
	if handler["type"] != "command" || handler["command"] != "openrecord run guard finish" {
		t.Errorf("hooks.Stop handler = %#v, want a command calling `openrecord run guard finish`", handler)
	}
}

func TestGuardAddsTheWorktreesDirectoryOnce(t *testing.T) {
	settings := map[string]any{"permissions": map[string]any{"additionalDirectories": []any{"../docs"}}}
	first := mergeGuardWorktrees(settings, "../app-worktrees")
	second := mergeGuardWorktrees(settings, "../app-worktrees")
	if first.Action != "created" || second.Action != "unchanged" {
		t.Errorf("actions = %q, %q; want created then unchanged", first.Action, second.Action)
	}
	dirs := settings["permissions"].(map[string]any)["additionalDirectories"].([]any)
	if len(dirs) != 2 || dirs[0] != "../docs" || dirs[1] != "../app-worktrees" {
		t.Errorf("additionalDirectories = %v, want the existing entry kept and ours appended once", dirs)
	}
}

// Task 27: protect installs the UserPromptSubmit hook that grants the
// records the person names, once, with no matcher.
func TestGuardInstallsThePromptHookOnce(t *testing.T) {
	settings := map[string]any{}
	for range 2 {
		if _, err := applyGuard(settings); err != nil {
			t.Fatal(err)
		}
	}
	entries, ok := settings["hooks"].(map[string]any)["UserPromptSubmit"].([]any)
	if !ok || len(entries) != 1 {
		t.Fatalf("hooks.UserPromptSubmit = %#v, want exactly one entry after two merges", entries)
	}
	entry := entries[0].(map[string]any)
	if _, hasMatcher := entry["matcher"]; hasMatcher {
		t.Errorf("UserPromptSubmit takes no matcher: %#v", entry)
	}
	if handler := entry["hooks"].([]any)[0].(map[string]any); handler["command"] != "openrecord run guard prompt" {
		t.Errorf("handler = %#v", handler)
	}
}
