// action.go implements `openrecord run guard action` (alias `hook check`) — the message layer behind the
// Claude Code PreToolUse hook that `openrecord protect` installs (see
// docs/reference/cli-claude-code.md#hook).
//
// The real barrier against an agent writing `.openrecord/` directly is the
// process sandbox and the Edit/Write permission deny rules the same `protect`
// installs — both enforced by Claude Code itself, outside this binary's
// reach. This command only decides what to TELL the agent: the matching
// `openrecord` command, handed back before (or instead of) a bare rejection.
// For a Bash call there is no sandboxed-by-construction signal this command
// can see into, so that half is a best-effort pattern match on the command
// text, documented as such, never the actual barrier.
//
// One thing is explicitly out of scope here: blocking a config file edit or
// a `record write`/`record edit` while an implementation run is in
// progress. That depends on state this binary does not have yet (a run's
// `run.json`), tracked by issue 15.
package guard

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/runs"
	"github.com/franwerner/open-record/internal/store"
)

// hookInput is the subset of Claude Code's PreToolUse stdin payload this
// command reads. Every other field (transcript_path, permission_mode...) is
// Claude Code's own business, never this command's.
type hookInput struct {
	HookEventName string `json:"hook_event_name"`
	// SessionID is the Claude Code session making the call: a record is
	// read only when this session was handed it (task 27). A subagent's
	// calls carry its parent session's id.
	SessionID string          `json:"session_id"`
	ToolName  string          `json:"tool_name"`
	ToolInput json.RawMessage `json:"tool_input"`
	// Cwd is the session's current directory, used only to resolve a
	// relative file path; Claude Code's file tools pass absolute ones.
	Cwd string `json:"cwd"`
}

// HookOutput is the exact shape Claude Code's PreToolUse hook contract reads
// on stdout: `hookSpecificOutput.{hookEventName,permissionDecision,
// permissionDecisionReason}` (verified against
// https://code.claude.com/docs/en/hooks, 2026-10-13 — the legacy top-level
// `decision`/`reason` form is documented as not used for PreToolUse).
type HookOutput struct {
	HookSpecificOutput hookSpecificOutput `json:"hookSpecificOutput"`
}

type hookSpecificOutput struct {
	HookEventName            string `json:"hookEventName"`
	PermissionDecision       string `json:"permissionDecision"`
	PermissionDecisionReason string `json:"permissionDecisionReason,omitempty"`
}

func allowDecision(eventName string) HookOutput {
	return HookOutput{HookSpecificOutput: hookSpecificOutput{
		HookEventName: orDefault(eventName, "PreToolUse"), PermissionDecision: "allow",
	}}
}

func orDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func denyDecision(eventName, reason string) HookOutput {
	return HookOutput{HookSpecificOutput: hookSpecificOutput{
		HookEventName: orDefault(eventName, "PreToolUse"), PermissionDecision: "deny", PermissionDecisionReason: reason,
	}}
}

// Action is the PreToolUse hook: raw is the tool call Claude Code sends on
// stdin. A write into the store or .claude/ is denied with the command to
// use instead; an Edit/Write/NotebookEdit on code is judged by the
// repository the file belongs to (issue 19, issue 20).
func Action(d Deps, h Hook, raw []byte) (HookOutput, error) {
	var input hookInput
	// Fails loud, not open: unparseable stdin means this command was miscalled
	// (or Claude Code's own payload shape changed), not a tool call to judge.
	// Letting that through as an implicit allow would be silent, and treating
	// it as a tool-call failure would hide a wiring problem behind a result
	// that looks like an ordinary decision.
	if err := json.Unmarshal(raw, &input); err != nil {
		return HookOutput{}, finding.Errorf(finding.CodeUsage, "hook check: stdin is not the PreToolUse JSON Claude Code sends: %v", err)
	}
	decision := decideHook(input)
	if decision.HookSpecificOutput.PermissionDecision == "allow" {
		switch input.ToolName {
		case "Edit", "Write", "NotebookEdit":
			if path := hookInputPath(input.ToolInput); path != "" {
				// The file is judged by the repository it belongs to —
				// a run's worktree, the main checkout, or another one —
				// never by where the session started (issue 20).
				repo := fileRepo(hookRepo(h), path, input.Cwd)
				rel, inside := repoRelative(repo, path, input.Cwd)
				state := guardState{}
				if inside {
					state = loadGuardState(d, repo)
				}
				if deny, reason := decideCodeEdit(rel, inside, state); deny {
					decision = denyDecision(input.HookEventName, reason)
				}
			}
		case "Bash":
			read := bashReads(hookBashCommand(input.ToolInput))
			if read.Folder {
				decision = denyDecision(input.HookEventName, readReason(recordRead{Folder: store.Root + "/"}))
				break
			}
			if len(read.Records) == 0 {
				break
			}
			granted := grantedTo(d, hookRepo(h), runs.SessionIDFrom(input.SessionID, h.SessionEnv))
			for _, record := range read.Records {
				if deny, reason := decideRecordRead(recordRead{Record: record}, granted); deny {
					decision = denyDecision(input.HookEventName, reason)
					break
				}
			}
		case "Read", "Grep":
			if target, ok := readTarget(input.ToolName, input.ToolInput); ok {
				path := hookInputPath(input.ToolInput)
				if path == "" {
					path = grepPath(input.ToolInput)
				}
				repo := fileRepo(hookRepo(h), path, input.Cwd)
				session := runs.SessionIDFrom(input.SessionID, h.SessionEnv)
				if deny, reason := decideRecordRead(target, grantedTo(d, repo, session)); deny {
					decision = denyDecision(input.HookEventName, reason)
				}
			}
		}
	}
	return decision, nil
}

// guardState is everything decideCodeEdit needs to know about the
// repository, gathered once by loadGuardState so the decision itself
// stays pure and unit-testable.
type guardState struct {
	// storeExists is false when the repository has no .openrecord/ at all
	// — not an openrecord project, so nothing here is gated.
	storeExists bool
	task        runs.OpenTask
	taskOpen    bool
	// configOwners maps a check's `config` file (repository-relative) to
	// the id of the check it configures.
	configOwners map[string]string
	// err is any run or checks artifact that could not be read or trusted.
	err error
	// openWorktrees are the worktrees of the repository's open runs, so a
	// denial can say where the same file is meant to be edited.
	openWorktrees []string
}

func loadGuardState(d Deps, repo string) guardState {
	if info, err := os.Stat(filepath.Join(repo, store.Root)); err != nil || !info.IsDir() {
		return guardState{}
	}
	state := guardState{storeExists: true}
	task, open, err := runs.OpenTaskIn(d.Runs, repo)
	if err != nil {
		state.err = err
		return state
	}
	state.task, state.taskOpen = task, open
	if !open {
		state.openWorktrees = runs.OpenRunWorktrees(runs.MainCheckout(d.Runs.Git, repo))
		return state
	}
	checks, err := store.LoadChecks(repo)
	if err != nil {
		if !store.IsChecksUndeclared(err) {
			state.err = err
		}
		return state
	}
	state.configOwners = map[string]string{}
	for _, item := range checks.Checks {
		for _, config := range item.Config {
			state.configOwners[filepath.ToSlash(filepath.Clean(config))] = item.ID
		}
	}
	return state
}

// decideCodeEdit is issue 19's half of `hook check`: every code change
// goes through a run, so an Edit/Write/NotebookEdit on a file inside the
// repository needs some run's task `in_progress`, and during that task a
// check's own configuration file is off limits — a task fixes what a
// check reports, it never loosens the check. A file outside the
// repository (the agent's own memory, a temporary file) is never gated,
// and neither is a repository with no store. Run state that cannot be
// read fails closed. Paths under .openrecord/ and .claude/ never reach
// here: decideHook already denies them.
func decideCodeEdit(rel string, inside bool, state guardState) (bool, string) {
	if !inside || !state.storeExists {
		return false, ""
	}
	if state.err != nil {
		return true, "cannot tell whether a task is in progress (" + state.err.Error() + "), so editing `" + rel +
			"` is refused: an unreadable run must never read as permission. Fix or remove that run until " +
			"`openrecord run list` reads cleanly."
	}
	if !state.taskOpen {
		where := ""
		if len(state.openWorktrees) > 0 {
			var paths []string
			for _, wt := range state.openWorktrees {
				paths = append(paths, "`"+filepath.ToSlash(filepath.Join(wt, rel))+"`")
			}
			where = "Open runs work in their worktrees — edit " + strings.Join(paths, " or ") +
				" instead, with a task of that run in progress (`openrecord run task start <run> <task>`). "
		}
		return true, where + "editing `" + rel + "` needs a task in progress of the run whose worktree holds it: every code " +
			"change goes through a run, and every run works in its own worktree, never in the main checkout. " +
			"Open one with `openrecord run start --scope <records>` (or `openrecord run start --reason \"<why>\"` " +
			"when no record stands behind the change), split it with `openrecord run tasks set <run> --tasks '<JSON array>'` " +
			"(inline: under the guard a pipe keeps the call sandboxed and it cannot write), start a task " +
			"with `openrecord run task start <run> <task>`, and close it with `openrecord run task done <run> <task>`."
	}
	if owner, ok := state.configOwners[rel]; ok {
		return true, "`" + rel + "` configures check `" + owner + "`, and task `" + state.task.TaskID + "` of run `" +
			state.task.RunID + "` never changes the checks that judge it: fix the code the check reports instead. " +
			"If the configuration itself is wrong, that is a decision for a person — set a gap."
	}
	return false, ""
}

// decideHook is the pure decision this command exists to make, kept separate
// from the stdin/stdout plumbing above so it is unit-testable directly. It
// fails open on anything it does not specifically recognize as a direct
// write into the store or the agent's own configuration: an unrecognized
// tool name, an unrecognized tool_input shape, and Read/Glob/Grep (and every
// other read-only tool) are all allowed here. The one thing it blocks is a
// write aimed at a path only `openrecord` itself may write; a record read is
// judged afterwards, in Action, against the session's grants (reads.go).
func decideHook(input hookInput) HookOutput {
	switch input.ToolName {
	case "Edit", "Write", "NotebookEdit":
		if path := hookInputPath(input.ToolInput); path != "" {
			if deny, reason := decideWritePath(path); deny {
				return denyDecision(input.HookEventName, reason)
			}
		}
	case "Bash":
		if runsGuardHook(hookBashCommand(input.ToolInput)) {
			return denyDecision(input.HookEventName, "`openrecord run guard …` (and `openrecord hook …`) are Claude Code's hooks: "+
				"Claude Code runs them on its own events, never the agent. To read a record, use `openrecord search`.")
		}
		if deny, reason := decideBashCommand(hookBashCommand(input.ToolInput)); deny {
			return denyDecision(input.HookEventName, reason)
		}
	}
	return allowDecision(input.HookEventName)
}

func hookInputPath(raw json.RawMessage) string {
	var fields struct {
		FilePath     string `json:"file_path"`
		NotebookPath string `json:"notebook_path"`
	}
	if err := json.Unmarshal(raw, &fields); err != nil {
		return ""
	}
	if fields.FilePath != "" {
		return fields.FilePath
	}
	return fields.NotebookPath
}

func grepPath(raw json.RawMessage) string {
	var fields struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(raw, &fields); err != nil {
		return ""
	}
	return fields.Path
}

func hookBashCommand(raw json.RawMessage) string {
	var fields struct {
		Command string `json:"command"`
	}
	if err := json.Unmarshal(raw, &fields); err != nil {
		return ""
	}
	return fields.Command
}

// storeRelativePath reports the path from the store (or the agent's own
// configuration) root down — e.g. ".openrecord/components.json" or
// ".claude/settings.json" — when raw names a location inside either.
// Claude Code's file tools pass an absolute path in practice; this also
// accepts a bare relative one, since nothing here depends on which it gets.
func storeRelativePath(raw string) (string, bool) {
	clean := filepath.ToSlash(raw)
	for _, root := range []string{store.Root, ".claude"} {
		if marker := "/" + root + "/"; strings.Contains(clean, marker) {
			return clean[strings.Index(clean, marker)+1:], true
		}
		if clean == root || strings.HasPrefix(clean, root+"/") {
			return clean, true
		}
	}
	return clean, false
}

// decideWritePath classifies an Edit/Write/NotebookEdit target, naming the
// one `openrecord` command that should have been used instead. Every branch
// here denies — reaching this function at all already means the path
// resolved inside the store or `.claude/`.
func decideWritePath(raw string) (bool, string) {
	rel, inside := storeRelativePath(raw)
	if !inside {
		return false, ""
	}
	if rel == ".claude" || strings.HasPrefix(rel, ".claude/") {
		return true, "`.claude/` is installed by `openrecord protect` and `openrecord deploy`, never edited directly by the agent — re-run them to change it."
	}
	if rel == store.ComponentsFile {
		return true, "`" + store.ComponentsFile + "` is written only by `openrecord component add` / `openrecord component remove`."
	}
	if rel == store.ActorsFile {
		return true, "`" + store.ActorsFile + "` is written only by `openrecord actor add` / `openrecord actor edit` / `openrecord actor remove`."
	}
	if rel == store.ChecksFile {
		return true, "`" + store.ChecksFile + "` is written only by `openrecord check add` / `openrecord check remove`."
	}
	if rel == store.WorkspaceFile {
		return true, "`" + store.WorkspaceFile + "` is written only by `openrecord workspace prepare add` / `openrecord workspace prepare remove`."
	}
	if rel == store.SandboxFile {
		return true, "`" + store.SandboxFile + "` is written only by `openrecord sandbox add` / `openrecord sandbox edit` / `openrecord sandbox remove`."
	}
	if filepath.Base(rel) == store.IndexFile {
		return true, "`" + store.IndexFile + "` is written only by `openrecord level add` (a component's own index comes from `openrecord component add`)."
	}
	if strings.HasPrefix(rel, store.Root+"/"+string(store.Decisions)+"/") || strings.HasPrefix(rel, store.Root+"/"+string(store.Specs)+"/") {
		return true, "a record under `" + store.Root + "/` is written only by `openrecord record write` / `openrecord record edit`."
	}
	return true, "nothing under `" + store.Root + "/` is written directly; use the matching `openrecord` command."
}

// bashWritePattern recognizes an obvious write shape, as whole words/operators
// — never a bare substring — so a read-only command that happens to contain
// one of these letters inside another word (`grep warm ...`, `scp` is not
// matched by `\bcp\b`) is not mistaken for a write. See docs/reference/cli-claude-code.md#hook: this
// is a best-effort pattern match, not a security boundary, and it does not
// try to be airtight against a command that deliberately works around it.
var bashWritePattern = regexp.MustCompile(`>|\btee\b|\bsed\s+(-i|--in-place)\b|\b(cp|mv|rm)\b|\bgit\s+(checkout|restore)\b`)

// commitMessageFlag finds a `git commit` message option — `-m`, `--message`,
// either followed by a space or an `=` — right before a quoted value.
var commitMessageFlag = regexp.MustCompile(`(?:^|\s)(?:-m|--message)(?:=|\s+)$`)

// withoutCommitMessages blanks out the quoted value of every `-m`/`--message`
// option in a command that runs `git commit`: a commit message is text the
// shell never executes (task 22 has the agent commit the store's compliance
// files, and a message like "Co-Authored-By: A <a@b>" carries a `>`). Every
// other quoted text — a payload handed to `bash -c`, `eval`, or a `$(...)`
// inside double quotes — is left alone, because the shell does run it.
func withoutCommitMessages(command string) string {
	if !strings.Contains(command, "git") || !strings.Contains(command, "commit") {
		return command
	}
	out := []rune(command)
	for index := 0; index < len(out); index++ {
		quote := out[index]
		if quote != '\'' && quote != '"' {
			continue
		}
		if !commitMessageFlag.MatchString(string(out[:index])) {
			continue
		}
		end := index + 1
		for end < len(out) && out[end] != quote {
			if quote == '"' && out[end] == '\\' && end+1 < len(out) {
				end++
			}
			end++
		}
		for blank := index + 1; blank < end && blank < len(out); blank++ {
			out[blank] = ' '
		}
		index = end
	}
	return string(out)
}

// decideBashCommand is the Bash half of decideHook: deny when the command
// text looks like it writes directly into the store or into the agent's own
// `.claude/` configuration, allow an `openrecord` invocation outright, and
// allow anything that never mentions either guarded path at all (which
// covers every ordinary read-only command without needing to name each one).
//
// The deny-pattern scan always runs over the FULL command text, never just
// its leading word. An earlier version returned allow as soon as the command
// started with "openrecord ", which let a chained command slip straight
// through — `openrecord status && sed -i 's/a/b/' .openrecord/components.json`
// starts with a harmless `openrecord` call, but `&&` hands Bash a second
// command the old fast path never looked at. There is deliberately no
// "starts with openrecord, so skip the rest" shortcut any more: scanning the
// whole string first means `openrecord status && cat foo` still allows (no
// guarded path, no write pattern, anywhere in the string) while the chained
// write above denies.
func decideBashCommand(command string) (bool, string) {
	trimmed := strings.TrimSpace(command)
	if trimmed == "" {
		return false, ""
	}
	// A commit message is the one quoted text that is never run: a `>` or
	// an `rm` inside one is not a write (task 22 has the agent commit the
	// store's compliance files). Everything else, quoted or not, is scanned,
	// and the path checks below always read the whole command.
	// A stream sent to /dev/null or onto another stream writes no file: a
	// read that silences its errors is not a write (the shop baseline's false
	// denials, task 27).
	if !bashWritePattern.MatchString(harmlessRedirect.ReplaceAllString(withoutCommitMessages(trimmed), " ")) {
		return false, ""
	}
	if strings.Contains(trimmed, ".claude") {
		return true, "this command looks like it writes into `.claude/` directly; `.claude/` is installed by " +
			"`openrecord protect` and `openrecord deploy`, never edited directly by the agent — re-run them " +
			"to change it. This is a best-effort pattern match, not the real barrier — the process sandbox is what " +
			"actually blocks the write."
	}
	if !strings.Contains(trimmed, store.Root) {
		return false, ""
	}
	return true, "this command looks like it writes into `" + store.Root + "/` directly, outside `openrecord`; " +
		"use the matching `openrecord` command instead (`record write`/`record edit`, `component add`/`component remove`, " +
		"`level add`...). This is a best-effort pattern match, not the real barrier — the process sandbox is what actually " +
		"blocks the write."
}
