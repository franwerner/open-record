// settings.go holds the merge behind `openrecord protect` (protect.go): it merges
// Claude-Code-specific protection into the project's `.claude/settings.json`
// so writes to `.openrecord/` (and to `.claude/` itself) only ever happen
// through this binary — see docs/reference/cli-claude-code.md#protect.
//
// Four layers, all described on
// https://code.claude.com/docs/en/settings, https://code.claude.com/docs/en/sandboxing,
// https://code.claude.com/docs/en/permissions and https://code.claude.com/docs/en/hooks
// (verified 2026-10-13; the Stop hook 2026-11-08):
//
//  1. `permissions.deny`: `Edit(...)` rules, which cover every built-in tool
//     that edits files by path (Write, NotebookEdit included).
//  2. `sandbox.*`: the process sandbox denies filesystem writes under
//     `.openrecord/` and under `.claude/`, with only the `openrecord` binary
//     itself excluded, the unsandboxed-retry escape hatch disabled, and the
//     whole configuration set to fail closed if the sandbox cannot start.
//  3. `hooks.PreToolUse`: a hook that calls `openrecord hook check` for a
//     human-readable explanation when something is blocked, and that denies
//     editing code with no run task in progress (issue 19).
//  4. `hooks.Stop`: a hook that calls `openrecord hook stop`, so a run task
//     is never left in progress without anyone being told (issue 19).
//
// The merge preserves whatever the project's `.claude/settings.json` already
// holds — an unrelated top-level key, an unrelated entry already in an array
// this touches — and is idempotent: applying it twice in a row produces
// byte-identical output, because every merge only ever appends a missing
// entry in a fixed position and never reorders what was already there.
package guard

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// guardSettingsPath is where Claude Code reads shared, checked-in project
// settings (see docs/en/settings#settings-files-and-precedence) — distinct
// from `.claude/settings.local.json`, which is per-developer and gitignored,
// and from user or managed settings, which this binary never touches.
const guardSettingsPath = ".claude/settings.json"

// SettingsPath is guardSettingsPath, for callers outside the feature.
const SettingsPath = guardSettingsPath

// guardDenyEditPaths keep Claude Code's own Edit/Write/NotebookEdit tools out
// of the store and out of the agent's own configuration. Anchored with one
// leading slash: a `/path` rule in project settings resolves to
// `<primary working directory>/path` regardless of the session's current
// working directory, while a bare `path` would instead anchor at the
// session's cwd — which only coincides with the project root when the
// session happened to start there (see docs/en/permissions#read-and-edit).
// The original task note proposed the bare form; corrected here against the
// documentation, which states the two forms resolve differently.
var guardDenyEditPaths = []string{
	"/" + store.Root + "/**",
	"/.claude/**",
}

// guardSandboxExcludedCommand is the one command allowed to write where the
// sandbox otherwise denies every write: the binary itself. Entries use the
// `Bash(...)` rule syntax, where a pattern without a wildcard is an exact
// match — bare "openrecord" would only cover the binary run with no
// arguments, so every real write stayed sandboxed and failed. The ` *`
// suffix covers its arguments and nothing else: a call leaves the sandbox
// only when every command in it matches, and a redirect, a `cd` or a `$(...)`
// keeps it sandboxed (see docs/en/sandboxing#run-commands-outside-the-sandbox-with-excludedcommands),
// so `openrecord version; python3 ...` cannot ride along.
const guardSandboxExcludedCommand = "openrecord *"

// guardAllowBashRule lets that excluded command run without a prompt. An
// excluded command goes through the regular permission flow, so without it
// every `openrecord` call would ask for confirmation in the default mode.
const guardAllowBashRule = "Bash(" + guardSandboxExcludedCommand + ")"

// guardSandboxDenyWritePaths keep the sandbox's own write denial in step with
// guardDenyEditPaths above: the store and the agent's own `.claude/`
// configuration, both relative to the project root when this configuration
// lives in `.claude/settings.json` (project settings) — the convention
// `sandbox.filesystem.*` paths follow, which is a different convention than
// the `permissions` rules above (see docs/en/sandboxing#filesystem-isolation:
// "the relative path `.` resolves to the project root when the configuration
// lives in project settings"). Without the second entry, a sandboxed Bash
// write such as `sed -i ... .claude/settings.json` was never denied at the
// OS level — only `.openrecord/**` was.
var guardSandboxDenyWritePaths = []string{
	store.Root + "/**",
	".claude/**",
}

// guardHookCommand is both the hook's shell command and the marker this
// package searches an existing `hooks.PreToolUse` array for, so a second
// `protect` recognizes its own entry instead of appending a duplicate.
const guardHookCommand = "openrecord run guard action"

// guardLegacyHookCommand and guardLegacyStopCommand are the names these
// hooks had before they moved under `run guard`: a settings file that still
// calls them is rewritten in place by the next `protect`, never duplicated.
const (
	guardLegacyHookCommand = "openrecord hook check"
	guardLegacyStopCommand = "openrecord hook stop"
)

// Change is one setting protect merged: created, updated (with a note saying
// what it was) or unchanged. Its JSON is the same shape deploy reports for a
// file, so a reader of either command reads one vocabulary.
type Change struct {
	Path   string `json:"path"`
	Action string `json:"action"`
	Note   string `json:"note,omitempty"`
}

// The actions a Change reports.
const (
	ChangeCreated   = "created"
	ChangeUpdated   = "updated"
	ChangeUnchanged = "unchanged"
)

// GuardReport is the guard half of `protect`'s report.
type GuardReport struct {
	SettingsPath string   `json:"settings_path"`
	Changes      []Change `json:"changes"`
	// UserSettingsPath and UserChanges are the user-level half (option A).
	UserSettingsPath string   `json:"user_settings_path"`
	UserChanges      []Change `json:"user_changes"`
}

// loadGuardSettings reads `.claude/settings.json` as a generic document, so
// every key this merge does not know about round-trips untouched. A missing
// file reads as empty — there is nothing to preserve yet. A file that exists
// but is not valid JSON fails loudly rather than being silently replaced.
func loadGuardSettings(d Deps, repo string) (map[string]any, error) {
	full := filepath.Join(repo, filepath.FromSlash(guardSettingsPath))
	raw, err := d.Config.ReadFile(full)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return map[string]any{}, nil
		}
		return nil, finding.Errorf(finding.CodeUsage, "read %s: %v", guardSettingsPath, err)
	}
	var settings map[string]any
	if err := json.Unmarshal(raw, &settings); err != nil {
		return nil, finding.Errorf(finding.CodeUsage, "%s is not valid JSON: %v", guardSettingsPath, err)
	}
	if settings == nil {
		settings = map[string]any{}
	}
	return settings, nil
}

// saveGuardSettings writes the merged document back. encoding/json sorts a
// map's keys on every Marshal, so re-running the merge against its own
// previous output (nothing left to add, only entries this command itself
// already appended, in the same order) produces byte-identical bytes.
func saveGuardSettings(d Deps, repo string, settings map[string]any) error {
	raw, err := marshalSettings(settings)
	if err != nil {
		return err
	}
	full := filepath.Join(repo, filepath.FromSlash(guardSettingsPath))
	if err := d.Config.MkdirAll(filepath.Dir(full)); err != nil {
		return finding.Errorf(finding.CodeUsage, "create %s: %v", filepath.Dir(guardSettingsPath), err)
	}
	return d.Config.WriteFile(full, raw)
}

// marshalSettings is a settings document's bytes as written: indented, keys
// sorted, ending in a newline.
func marshalSettings(settings map[string]any) ([]byte, error) {
	raw, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(raw, '\n'), nil
}

// applyGuard merges every layer into settings in place and reports exactly
// what it touched, each fact sorted by its own label so the report reads the
// same regardless of map iteration order.
func applyGuard(settings map[string]any) ([]Change, error) {
	var changes []Change

	denyChanges, err := mergeGuardDenyRules(settings)
	if err != nil {
		return nil, err
	}
	changes = append(changes, denyChanges...)

	sandboxChanges, err := mergeGuardSandbox(settings)
	if err != nil {
		return nil, err
	}
	changes = append(changes, sandboxChanges...)

	hookChanges, err := mergeGuardHook(settings)
	if err != nil {
		return nil, err
	}
	changes = append(changes, hookChanges...)

	sort.Slice(changes, func(i, j int) bool { return changes[i].Path < changes[j].Path })
	return changes, nil
}

func mergeGuardDenyRules(settings map[string]any) ([]Change, error) {
	permissions, err := asGuardObject(settings["permissions"], "permissions")
	if err != nil {
		return nil, err
	}
	deny, err := asGuardStringArray(permissions["deny"], "permissions.deny")
	if err != nil {
		return nil, err
	}

	var changes []Change
	for _, rule := range guardDenyEditPaths {
		wanted := "Edit(" + rule + ")"
		action := ChangeCreated
		if containsGuardString(deny, wanted) {
			action = ChangeUnchanged
		} else {
			deny = append(deny, wanted)
		}
		changes = append(changes, Change{Path: "permissions.deny: " + wanted, Action: action})
	}

	permissions["deny"] = guardStringsToAny(deny)

	allow, err := asGuardStringArray(permissions["allow"], "permissions.allow")
	if err != nil {
		return nil, err
	}
	allowAction := ChangeCreated
	if containsGuardString(allow, guardAllowBashRule) {
		allowAction = ChangeUnchanged
	} else {
		allow = append(allow, guardAllowBashRule)
	}
	permissions["allow"] = guardStringsToAny(allow)
	changes = append(changes, Change{Path: "permissions.allow: " + guardAllowBashRule, Action: allowAction})

	settings["permissions"] = permissions
	return changes, nil
}

func mergeGuardSandbox(settings map[string]any) ([]Change, error) {
	sandbox, err := asGuardObject(settings["sandbox"], "sandbox")
	if err != nil {
		return nil, err
	}

	var changes []Change

	enabled, err := ensureGuardBool(sandbox, "enabled", "sandbox.enabled", true)
	if err != nil {
		return nil, err
	}
	changes = append(changes, enabled)

	failClosed, err := ensureGuardBool(sandbox, "failIfUnavailable", "sandbox.failIfUnavailable", true)
	if err != nil {
		return nil, err
	}
	changes = append(changes, failClosed)

	noEscape, err := ensureGuardBool(sandbox, "allowUnsandboxedCommands", "sandbox.allowUnsandboxedCommands", false)
	if err != nil {
		return nil, err
	}
	changes = append(changes, noEscape)

	excluded, err := asGuardStringArray(sandbox["excludedCommands"], "sandbox.excludedCommands")
	if err != nil {
		return nil, err
	}
	excludedAction := ChangeCreated
	if containsGuardString(excluded, guardSandboxExcludedCommand) {
		excludedAction = ChangeUnchanged
	} else {
		excluded = append(excluded, guardSandboxExcludedCommand)
	}
	sandbox["excludedCommands"] = guardStringsToAny(excluded)
	changes = append(changes, Change{Path: "sandbox.excludedCommands: " + guardSandboxExcludedCommand, Action: excludedAction})

	filesystem, err := asGuardObject(sandbox["filesystem"], "sandbox.filesystem")
	if err != nil {
		return nil, err
	}
	denyWrite, err := asGuardStringArray(filesystem["denyWrite"], "sandbox.filesystem.denyWrite")
	if err != nil {
		return nil, err
	}
	for _, path := range guardSandboxDenyWritePaths {
		action := ChangeCreated
		if containsGuardString(denyWrite, path) {
			action = ChangeUnchanged
		} else {
			denyWrite = append(denyWrite, path)
		}
		changes = append(changes, Change{Path: "sandbox.filesystem.denyWrite: " + path, Action: action})
	}
	filesystem["denyWrite"] = guardStringsToAny(denyWrite)

	sandbox["filesystem"] = filesystem
	settings["sandbox"] = sandbox
	return changes, nil
}

// guardStopCommand is the Stop hook (issue 19): it reminds an agent, once,
// that a run task is still in progress before it ends its turn. Like
// guardHookCommand, it doubles as the marker a second emit recognizes.
const guardStopCommand = "openrecord run guard finish"

// guardStartCommand is the SessionStart hook (issue 23).
const guardStartCommand = "openrecord run guard start"

// guardPromptCommand is the UserPromptSubmit hook (task 27): it grants the
// session the records the person names in a message.
const guardPromptCommand = "openrecord run guard prompt"

func mergeGuardHook(settings map[string]any) ([]Change, error) {
	hooks, err := asGuardObject(settings["hooks"], "hooks")
	if err != nil {
		return nil, err
	}
	var changes []Change
	preToolUse, err := mergeGuardHookEvent(hooks, "PreToolUse", guardHookCommand, guardLegacyHookCommand, "*")
	if err != nil {
		return nil, err
	}
	changes = append(changes, preToolUse)
	// Stop takes no matcher: Claude Code ignores one on this event.
	stop, err := mergeGuardHookEvent(hooks, "Stop", guardStopCommand, guardLegacyStopCommand, "")
	if err != nil {
		return nil, err
	}
	changes = append(changes, stop)
	// SessionStart takes the session's photo (issue 23); no matcher, so it
	// runs on startup, resume, clear and compact alike — and keeps the
	// photo a resumed session already has.
	start, err := mergeGuardHookEvent(hooks, "SessionStart", guardStartCommand, "", "")
	if err != nil {
		return nil, err
	}
	changes = append(changes, start)
	// UserPromptSubmit takes no matcher either: it runs on every message.
	prompt, err := mergeGuardHookEvent(hooks, "UserPromptSubmit", guardPromptCommand, "", "")
	if err != nil {
		return nil, err
	}
	changes = append(changes, prompt)
	settings["hooks"] = hooks
	return changes, nil
}

// mergeGuardHookEvent appends one command hook under hooks[event] unless
// an entry already calls command, so a second emit never duplicates it.
// An empty matcher leaves the key out entirely.
func mergeGuardHookEvent(hooks map[string]any, event, command, legacy, matcher string) (Change, error) {
	var entries []any
	if raw, present := hooks[event]; present {
		list, ok := raw.([]any)
		if !ok {
			return Change{}, finding.Errorf(finding.CodeUsage, "%s: hooks.%s is not a JSON array; cannot merge the guard configuration into it", guardSettingsPath, event)
		}
		entries = list
	}
	label := "hooks." + event + ": " + command
	for _, entry := range entries {
		if object, ok := entry.(map[string]any); ok && guardHookEntryHasCommand(object, command) {
			hooks[event] = entries
			return Change{Path: label, Action: ChangeUnchanged}, nil
		}
	}
	// An install from before the rename: rewrite its command in place.
	for _, entry := range entries {
		if legacy == "" {
			break
		}
		object, ok := entry.(map[string]any)
		if !ok || !guardHookEntryHasCommand(object, legacy) {
			continue
		}
		for _, item := range object["hooks"].([]any) {
			if handler, ok := item.(map[string]any); ok && handler["command"] == legacy {
				handler["command"] = command
			}
		}
		hooks[event] = entries
		return Change{Path: label, Action: ChangeUpdated, Note: "was " + legacy}, nil
	}
	entry := map[string]any{
		"hooks": []any{
			map[string]any{
				"type":    "command",
				"command": command,
				"timeout": float64(10),
			},
		},
	}
	if matcher != "" {
		entry["matcher"] = matcher
	}
	hooks[event] = append(entries, entry)
	return Change{Path: label, Action: ChangeCreated}, nil
}

func guardHookEntryHasCommand(entry map[string]any, command string) bool {
	list, ok := entry["hooks"].([]any)
	if !ok {
		return false
	}
	for _, item := range list {
		handler, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if found, _ := handler["command"].(string); found == command {
			return true
		}
	}
	return false
}

// asGuardObject reads a JSON object field, treating an absent key as an
// empty object to create. A key present but holding anything else (an array,
// a string...) is left as an error: silently coercing it would either lose
// whatever was there or merge into something the project never meant as this
// kind of value.
func asGuardObject(value any, label string) (map[string]any, error) {
	if value == nil {
		return map[string]any{}, nil
	}
	object, ok := value.(map[string]any)
	if !ok {
		return nil, finding.Errorf(finding.CodeUsage, "%s: %s is not a JSON object; cannot merge the guard configuration into it", guardSettingsPath, label)
	}
	return object, nil
}

func asGuardStringArray(value any, label string) ([]string, error) {
	if value == nil {
		return nil, nil
	}
	list, ok := value.([]any)
	if !ok {
		return nil, finding.Errorf(finding.CodeUsage, "%s: %s is not a JSON array; cannot merge the guard configuration into it", guardSettingsPath, label)
	}
	out := make([]string, 0, len(list))
	for _, item := range list {
		text, ok := item.(string)
		if !ok {
			return nil, finding.Errorf(finding.CodeUsage, "%s: %s has a non-string entry; cannot merge the guard configuration into it", guardSettingsPath, label)
		}
		out = append(out, text)
	}
	return out, nil
}

func containsGuardString(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

func guardStringsToAny(list []string) []any {
	out := make([]any, len(list))
	for i, item := range list {
		out[i] = item
	}
	return out
}

// ensureGuardBool pins a boolean field to the value the guard requires,
// reporting whether it was already there, newly added, or forced to a
// different value than the project had set. These three keys are structural
// requirements of the design (the sandbox has to be on, failing closed, and
// unable to fall back to unsandboxed execution), so a conflicting existing
// value is corrected rather than left as a silent gap in the guard.
func ensureGuardBool(object map[string]any, key, label string, want bool) (Change, error) {
	existing, present := object[key]
	if !present {
		object[key] = want
		return Change{Path: label, Action: ChangeCreated}, nil
	}
	current, ok := existing.(bool)
	if !ok {
		return Change{}, finding.Errorf(finding.CodeUsage, "%s: %s is not a boolean; cannot merge the guard configuration into it", guardSettingsPath, label)
	}
	if current == want {
		return Change{Path: label, Action: ChangeUnchanged}, nil
	}
	object[key] = want
	return Change{Path: label, Action: ChangeUpdated, Note: fmt.Sprintf("was %v, now %v", current, want)}, nil
}

// mergeGuardWorktrees adds the directory every run's worktree lives in
// (issue 20) to permissions.additionalDirectories, so a session started in
// the main checkout can build and test inside a run's worktree: Claude
// Code's sandbox only lets commands write in the session's own directory
// and the ones added here. One entry for all runs, so nothing is ever left
// to clean up when a run ends. entry is relative to the repository, so the
// committed settings hold on any clone.
func mergeGuardWorktrees(settings map[string]any, entry string) Change {
	label := "permissions.additionalDirectories: " + entry
	permissions, _ := settings["permissions"].(map[string]any)
	if permissions == nil {
		permissions = map[string]any{}
	}
	dirs, _ := asGuardStringArray(permissions["additionalDirectories"], "permissions.additionalDirectories")
	action := ChangeCreated
	if containsGuardString(dirs, entry) {
		action = ChangeUnchanged
	} else {
		dirs = append(dirs, entry)
	}
	permissions["additionalDirectories"] = guardStringsToAny(dirs)
	settings["permissions"] = permissions
	return Change{Path: label, Action: action}
}

// guardUserDenyRule is the one permission the user-level guard adds: Claude
// Code's file tools can never edit any .openrecord/, whichever directory a
// session starts in. `//` makes the pattern absolute; a bare `**/...` is
// read relative to the session's directory and misses a store above it.
const guardUserDenyRule = "Edit(//**/.openrecord/**)"

func loadUserSettings(d Deps, path string) (map[string]any, error) {
	raw, err := d.Config.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return map[string]any{}, nil
		}
		return nil, finding.Errorf(finding.CodeUsage, "read %s: %v", path, err)
	}
	var settings map[string]any
	if err := json.Unmarshal(raw, &settings); err != nil {
		return nil, finding.Errorf(finding.CodeUsage, "%s is not valid JSON: %v", path, err)
	}
	if settings == nil {
		settings = map[string]any{}
	}
	return settings, nil
}

func saveUserSettings(d Deps, path string, settings map[string]any) error {
	raw, err := marshalSettings(settings)
	if err != nil {
		return err
	}
	if err := d.Config.MkdirAll(filepath.Dir(path)); err != nil {
		return finding.Errorf(finding.CodeUsage, "create %s: %v", filepath.Dir(path), err)
	}
	return d.Config.WriteFile(path, raw)
}

// applyUserGuard is the user-level half of `protect` (issue 19, option A):
// Claude Code does not load a project's .claude/settings.json when a
// session starts in a subdirectory, so the run guard hooks and an absolute
// Edit deny also go into the user's settings. Never the sandbox, and never
// a deny on .claude/: both would reach every project the user opens, and
// the latter the user's own Claude configuration. Outside a repository
// with .openrecord/, the hooks decide nothing.
func applyUserGuard(settings map[string]any) ([]Change, error) {
	permissions, err := asGuardObject(settings["permissions"], "permissions")
	if err != nil {
		return nil, err
	}
	deny, err := asGuardStringArray(permissions["deny"], "permissions.deny")
	if err != nil {
		return nil, err
	}
	action := ChangeCreated
	if containsGuardString(deny, guardUserDenyRule) {
		action = ChangeUnchanged
	} else {
		deny = append(deny, guardUserDenyRule)
	}
	permissions["deny"] = guardStringsToAny(deny)
	settings["permissions"] = permissions
	changes := []Change{{Path: "permissions.deny: " + guardUserDenyRule, Action: action}}

	hookChanges, err := mergeGuardHook(settings)
	if err != nil {
		return nil, err
	}
	changes = append(changes, hookChanges...)
	sort.Slice(changes, func(i, j int) bool { return changes[i].Path < changes[j].Path })
	return changes, nil
}
