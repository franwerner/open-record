// hook.go implements `openrecord run guard action` (alias `hook check`) — the message layer behind the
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
package cli

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// hookInput is the subset of Claude Code's PreToolUse stdin payload this
// command reads. Every other field (session_id, cwd, transcript_path,
// permission_mode...) is Claude Code's own business, never this command's.
type hookInput struct {
	HookEventName string          `json:"hook_event_name"`
	ToolName      string          `json:"tool_name"`
	ToolInput     json.RawMessage `json:"tool_input"`
	// Cwd is the session's current directory, used only to resolve a
	// relative file path; Claude Code's file tools pass absolute ones.
	Cwd string `json:"cwd"`
}

// hookOutput is the exact shape Claude Code's PreToolUse hook contract reads
// on stdout: `hookSpecificOutput.{hookEventName,permissionDecision,
// permissionDecisionReason}` (verified against
// https://code.claude.com/docs/en/hooks, 2026-10-13 — the legacy top-level
// `decision`/`reason` form is documented as not used for PreToolUse).
type hookOutput struct {
	HookSpecificOutput hookSpecificOutput `json:"hookSpecificOutput"`
}

type hookSpecificOutput struct {
	HookEventName            string `json:"hookEventName"`
	PermissionDecision       string `json:"permissionDecision"`
	PermissionDecisionReason string `json:"permissionDecisionReason,omitempty"`
}

func allowDecision(eventName string) hookOutput {
	return hookOutput{HookSpecificOutput: hookSpecificOutput{
		HookEventName: orDefault(eventName, "PreToolUse"), PermissionDecision: "allow",
	}}
}

func orDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func denyDecision(eventName, reason string) hookOutput {
	return hookOutput{HookSpecificOutput: hookSpecificOutput{
		HookEventName: orDefault(eventName, "PreToolUse"), PermissionDecision: "deny", PermissionDecisionReason: reason,
	}}
}

func runHookCheck(env Env, args []string) error {
	if len(args) > 0 {
		return Errorf(finding.CodeUsage, "hook check takes no arguments, got %q — it reads the tool call as JSON on stdin", args[0])
	}
	raw, err := io.ReadAll(os.Stdin)
	if err != nil {
		return Errorf(finding.CodeUsage, "hook check: reading stdin: %v", err)
	}
	var input hookInput
	// Fails loud, not open: unparseable stdin means this command was miscalled
	// (or Claude Code's own payload shape changed), not a tool call to judge.
	// Letting that through as an implicit allow would be silent, and treating
	// it as a tool-call failure would hide a wiring problem behind a result
	// that looks like an ordinary decision.
	if err := json.Unmarshal(raw, &input); err != nil {
		return Errorf(finding.CodeUsage, "hook check: stdin is not the PreToolUse JSON Claude Code sends: %v", err)
	}
	decision := decideHook(input)
	if decision.HookSpecificOutput.PermissionDecision == "allow" {
		switch input.ToolName {
		case "Edit", "Write", "NotebookEdit":
			if path := hookInputPath(input.ToolInput); path != "" {
				// The file is judged by the repository it belongs to —
				// a run's worktree, the main checkout, or another one —
				// never by where the session started (issue 20).
				repo := fileRepo(hookRepo(env), path, input.Cwd)
				rel, inside := repoRelative(repo, path, input.Cwd)
				state := guardState{}
				if inside {
					state = loadGuardState(repo)
				}
				if deny, reason := decideCodeEdit(rel, inside, state); deny {
					decision = denyDecision(input.HookEventName, reason)
				}
			}
		}
	}
	return env.WriteJSON(decision)
}

// hookRepo is the repository a hook judges against: Claude Code's
// CLAUDE_PROJECT_DIR (the root the session started at), unless `--repo`
// was given explicitly. Never the working directory alone — an agent that
// `cd`-ed into src/ must not move the root along with it.
//
// A session started in a subdirectory gets that subdirectory as
// CLAUDE_PROJECT_DIR, which has no .openrecord/ of its own, so without an
// explicit `--repo` the root is found the same way every command finds it
// (discoverRepo): the nearest directory holding one, never past the git
// root. When none is found, nothing is gated.
func hookRepo(env Env) string {
	if env.RepoExplicit {
		return env.Repo
	}
	start := env.Repo
	if dir := strings.TrimSpace(os.Getenv("CLAUDE_PROJECT_DIR")); dir != "" {
		start = dir
	}
	return discoverRepo(start)
}

// repoRelative reports path relative to repo, slash-separated, and whether
// it lies inside repo at all (repo itself does not count: it is not a file
// anyone edits). A relative path is resolved against cwd first, or against
// repo when cwd is empty.
func repoRelative(repo, path, cwd string) (string, bool) {
	if !filepath.IsAbs(path) {
		base := cwd
		if base == "" {
			base = repo
		}
		path = filepath.Join(base, path)
	}
	// Both sides resolved through symlinks first: the same repository can
	// be spelled through a link on one side and its real path on the other
	// (a symlinked home, macOS's /tmp → /private/tmp), and comparing the
	// strings alone would read a file inside as outside — which here means
	// an edit the gate never sees.
	rel, err := filepath.Rel(resolveExisting(repo), resolveExisting(path))
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

// resolveExisting resolves every symlink in path, including when path
// itself does not exist yet (a Write creating a file, maybe inside a new
// directory): the deepest ancestor that exists is resolved and the rest
// is appended unchanged. Falls back to the cleaned path when nothing along
// it can be resolved.
func resolveExisting(path string) string {
	path = filepath.Clean(path)
	var rest []string
	current := path
	for {
		if resolved, err := filepath.EvalSymlinks(current); err == nil {
			return filepath.Join(append([]string{resolved}, rest...)...)
		}
		parent := filepath.Dir(current)
		if parent == current {
			return path
		}
		rest = append([]string{filepath.Base(current)}, rest...)
		current = parent
	}
}

// fileRepo is the openrecord repository path belongs to: the nearest
// directory holding .openrecord/ above the file, within its own git
// repository (a worktree's root counts as one). A relative path resolves
// against cwd, or the session's repository. With no store above the file,
// the session's repository stands, and decideCodeEdit leaves it ungated.
func fileRepo(sessionRepo, path, cwd string) string {
	if !filepath.IsAbs(path) {
		base := cwd
		if base == "" {
			base = sessionRepo
		}
		path = filepath.Join(base, path)
	}
	dir := resolveExisting(filepath.Dir(path))
	found := discoverRepo(dir)
	if isDir(filepath.Join(found, store.Root)) {
		return found
	}
	return sessionRepo
}

// guardState is everything decideCodeEdit needs to know about the
// repository, gathered once by loadGuardState so the decision itself
// stays pure and unit-testable.
type guardState struct {
	// storeExists is false when the repository has no .openrecord/ at all
	// — not an openrecord project, so nothing here is gated.
	storeExists bool
	task        openTask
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

func loadGuardState(repo string) guardState {
	if info, err := os.Stat(filepath.Join(repo, store.Root)); err != nil || !info.IsDir() {
		return guardState{}
	}
	state := guardState{storeExists: true}
	task, open, err := openTaskIn(repo)
	if err != nil {
		state.err = err
		return state
	}
	state.task, state.taskOpen = task, open
	if !open {
		state.openWorktrees = openRunWorktrees(mainCheckout(repo))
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
// other read-only tool) are all allowed. The one thing it blocks is a write
// aimed at a path only `openrecord` itself may write.
func decideHook(input hookInput) hookOutput {
	switch input.ToolName {
	case "Edit", "Write", "NotebookEdit":
		if path := hookInputPath(input.ToolInput); path != "" {
			if deny, reason := decideWritePath(path); deny {
				return denyDecision(input.HookEventName, reason)
			}
		}
	case "Bash":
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
	if !bashWritePattern.MatchString(withoutCommitMessages(trimmed)) {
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

// openRunWorktrees lists the worktrees of main's open runs, best effort:
// it only enriches a denial, so anything unreadable is simply left out.
func openRunWorktrees(main string) []string {
	ids, err := store.RunIDs(main)
	if err != nil {
		return nil
	}
	var worktrees []string
	for _, id := range ids {
		run, err := store.LoadRun(main, id)
		if err != nil || run.State != store.RunStateOpen || run.Worktree == "" {
			continue
		}
		worktrees = append(worktrees, run.Worktree)
	}
	return worktrees
}
