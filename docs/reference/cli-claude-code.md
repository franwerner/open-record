# CLI: Claude Code integration

<!-- summary: Exact reference for `deploy`, `protect`, `run guard` and `hook`: the Claude Code integration. -->

`deploy`, `protect`, `run guard`, `hook`. Global rules (output, exit codes, `--repo`):
[README.md](README.md#principles). Why the guard exists and why it targets agents:
[`../rationale/the-guard-blocks-agents.md`](../rationale/the-guard-blocks-agents.md).

## `deploy` {#deploy}

```
openrecord deploy [PATH]
```

```
openrecord deploy
openrecord deploy .claude
```

| Argument | Value |
| --- | --- |
| `PATH` | A Claude Code configuration directory. Default: `$CLAUDE_CONFIG_DIR` when set, `~/.claude` otherwise. At most one. |

Takes no flags; any flag is a usage error.

Writes under the target, from the repository's `deploy/` folder embedded in the binary — `deploy/`
holds exactly what is installed, at the same relative paths:

| Path | Content |
| --- | --- |
| `skills/<name>/SKILL.md` | Every bundled skill: `openrecord-ask`, `openrecord-audit`, `openrecord-capture`, `openrecord-consult`, `openrecord-implement`, `openrecord-mine`, `openrecord-onboard`, `openrecord-reconcile`, `openrecord-setup-search`. |
| `agents/<name>.md` | Every bundled subagent: `openrecord-explorer`, `openrecord-designer`, `openrecord-coder`, `openrecord-verifier`. |
| `_shared/<file>` | Files several skills or subagents read, e.g. `_shared/design.md`. |
| `.openrecord-emitted.json` | The path and content hash of every file written, across the three directories. |

- `{{OPENRECORD_SHARED}}` in a skill or subagent is replaced with the absolute path of the target's
  `_shared` directory. Nothing else is changed: every other byte equals the embedded source.
- There is one variant; every bundled file is always deployed.

Per file:

| Situation | Action |
| --- | --- |
| Shipped, absent on disk | `created` |
| Shipped, identical | `unchanged` |
| Shipped, differs, and what is on disk is what was last written, or was never recorded | `updated` |
| Shipped, differs from what was last written | `overwritten` |
| No longer shipped, matches what was last written | `removed`; an emptied directory is pruned |
| No longer shipped, edited locally | `kept`, and dropped from `.openrecord-emitted.json` |
| Never written by `deploy` | untouched, not reported |
| Listed in `.openrecord-emitted.json` but not a path under the target (absolute, empty, or climbing out with `..`) | `kept`, never read or removed, and dropped from `.openrecord-emitted.json` |

- An absent or unreadable `.openrecord-emitted.json` reads as empty.
- Deploying twice in a row is byte-identical.
- Symlinks inside the target are followed: a file reached through one is written, and removed when no longer shipped, where the link points. Why: [rationale](../rationale/deploy-remembers-what-it-wrote.md).
- Output: `{"into": "<absolute target>", "changes": [{"path": ..., "action": ..., "note": ...}], "counts": {...}}`; `note` is present on `overwritten`, `removed` and `kept`.

## `protect` {#protect}

```
openrecord protect [PATH]
```

```
openrecord protect
openrecord protect ../other-project
```

| Argument | Value |
| --- | --- |
| `PATH` | The project to protect. Default: the repository the command runs in. At most one. |

Takes no flags; any flag is a usage error.

### Project settings {#protect-project}

Merged into `<project>/.claude/settings.json`:

| # | Key | Value |
| --- | --- | --- |
| 1 | `permissions.deny` | `Edit(/.openrecord/**)`, `Edit(/.claude/**)` (the leading `/` anchors at the project root). |
| 2 | `sandbox.enabled` | `true` |
| 2 | `sandbox.failIfUnavailable` | `true` |
| 2 | `sandbox.allowUnsandboxedCommands` | `false` |
| 2 | `sandbox.filesystem.denyWrite` | `.openrecord/**`, `.claude/**` |
| 2 | `sandbox.excludedCommands` | `openrecord *` |
| 2 | `permissions.allow` | `Bash(openrecord *)` |
| 3 | `hooks.PreToolUse` | a hook running `openrecord run guard action` for every tool call |
| 4 | `hooks.Stop` | a hook running `openrecord run guard finish` |
| 5 | `hooks.SessionStart` | a hook running `openrecord run guard start` |
| 5 | `hooks.UserPromptSubmit` | a hook running `openrecord run guard prompt` |
| 6 | `permissions.additionalDirectories` | `../<repo>-worktrees`, relative; the directory is created empty if missing |

- A call leaves the sandbox only when every command in it matches `openrecord *`. A redirect, a `cd` or
  a `$(...)` keeps it sandboxed, and the sandbox has no network: a `search` or a ranked `impact` piped
  or chained with anything fails with `embeddings-unavailable` or `jev-unavailable`, and the message says
  to run the command on its own ([cli-find.md#search](cli-find.md#search)). `impact --for-review` fails the
  same way, with `reviewer-unavailable`.
- A write that fails because the call stayed sandboxed is reported by the binary as such (run the
  `openrecord` command on its own), not as a bare `read-only file system`.
- `git` is not excluded: a `git checkout`/`git restore` touching `.openrecord/` from the agent is
  blocked.
- Linux and WSL2 need `bubblewrap` and `socat` for the sandbox to start; with `failIfUnavailable`,
  Claude Code refuses to start without them. macOS needs neither.

### User settings {#protect-user}

Merged into `$CLAUDE_CONFIG_DIR/settings.json`, or `~/.claude/settings.json`:

- the four `run guard` hooks above;
- `permissions.deny: Edit(//**/.openrecord/**)` (`//` makes it absolute).

Never the sandbox, and never a deny on `.claude/`. A session started in a subdirectory of the project
has no sandbox; there, a shell write into `.openrecord/` is caught only by the hook's pattern match and
afterwards by the integrity hashes.

### Merge and report {#protect-report}

- Existing keys and array entries are preserved; a missing entry is appended in a fixed position.
  Running `protect` twice is byte-identical.
- The three structural `sandbox` booleans are set to the values above even when the settings disagree.
- Settings that still call `openrecord hook check` or `openrecord hook stop` are rewritten to the
  `run guard` commands.
- Output: `{"project": "...", "guard": {"settings_path": ..., "changes": [...], "user_settings_path": ...,
  "user_changes": [...]}}`. Each change's action is `created`, `unchanged` or `updated`.

## `run guard` {#run-guard}

Hook commands, run by Claude Code once `protect` installs them. Each reads one event as JSON on stdin and
takes no flags or arguments (except the global `--repo`). They decide nothing outside a repository that
has `.openrecord/`.

**Repository resolution** (all four): the start directory is `CLAUDE_PROJECT_DIR` (the session's start
directory), never the hook's working directory; from there, the usual walk
([README.md#the-repository](README.md#the-repository)). `--repo` wins over both. The root and every
file path are resolved through symlinks (for a file not created yet, its deepest existing directory).

### `run guard prompt` {#run-guard-prompt}

```
openrecord run guard prompt
```

Runs on `UserPromptSubmit`. Grants the session every record the person names by its path in the
message ([store-layout.md#grants](store-layout.md#grants), source `prompt`, id the event's `prompt_id`),
so the agent may read it ([`run guard action`](#run-guard-action)).

- A path is `decisions/…` or `specs/…` at the start of a word, after `@`, a quote, a backtick or a
  bracket, or right after `.openrecord/` (an absolute path); `.md` is optional. It is granted only when
  the record exists; an `INDEX.md` never is.
- A prompt starting with `<task-notification>` (a background task's result, delivered as a prompt)
  grants nothing.
- Never blocks the message and prints nothing: what this hook prints would become context.

### `run guard start` {#run-guard-start}

```
openrecord run guard start
```

Runs on `SessionStart`. Takes the session's photo: `HEAD` and every file git considers changed, each
with its content fingerprint.

- Once per session: a session that already has a photo keeps it (startup, resume, `/clear` and
  compaction all fire `SessionStart`).
- The photo is stored at `.openrecord/runs/.pending/<session-id>.json` in the main checkout. The first
  `run start` or `run task start` of that session (read from `CLAUDE_CODE_SESSION_ID`) moves it to
  `runs/<run>/sessions/<session-id>.json`; a later run of the same session gets a copy.
- Subagents share the orchestrator's session id.
- Pending photos older than 7 days are removed when any session starts.

With a photo, code changed during the session that no task covers (not already changed at session
start, not in a done task's files, and with no task of that repository's run in progress) makes
[`run guard finish`](#run-guard-finish) block once, and [`run task start`](cli-run.md#run-task-start)
refuse, naming the files.

### `run guard action` {#run-guard-action}

```
openrecord run guard action
```

Runs on `PreToolUse`. Reads `tool_name` and `tool_input` from stdin and ignores the rest. Prints a
Claude Code decision on stdout, exit `0`:

```json
{
  "hookSpecificOutput": {
    "hookEventName": "PreToolUse",
    "permissionDecision": "deny",
    "permissionDecisionReason": "`.openrecord/components.json` is written only by `openrecord component add` / `openrecord component remove`."
  }
}
```

```json
{ "hookSpecificOutput": { "hookEventName": "PreToolUse", "permissionDecision": "allow" } }
```

| Tool call | Decision | Reason points at |
| --- | --- | --- |
| `Edit`/`Write`/`NotebookEdit` on `.openrecord/components.json` | deny | `component add` / `component remove` |
| … on `.openrecord/actors.json` | deny | `actor add` / `actor edit` / `actor remove` |
| … on `.openrecord/checks.json` | deny | `check add` / `check remove` |
| … on `.openrecord/sandbox.json` | deny | `sandbox add` / `sandbox edit` / `sandbox remove` |
| … on `.openrecord/workspace.json` | deny | `workspace prepare add` / `workspace prepare remove` |
| … on a record under `decisions/` or `specs/` | deny | `record write` / `record edit` |
| … on an `INDEX.md` | deny | `level add` (or `component add`) |
| … on anything else under `.openrecord/` | deny | the matching command |
| … under `.claude/` | deny | `protect` and `deploy` |
| … on a file in the repository with no task of that repository's run `in_progress` | deny | `run start --scope`/`--reason`, `run tasks set`, `run task start` |
| … on a check's `config` file, with a task `in_progress` | deny | fix the code; a wrong configuration is a gap |
| … on any other file in the repository, with a task `in_progress` | allow | — |
| … outside the repository, or in a repository with no `.openrecord/` | allow | — |
| `Read` of a record (`.openrecord/decisions/**` or `.openrecord/specs/**`, not `INDEX.md`) granted to the call's session, or in an open run's plan | allow | — |
| `Read` of any other record, a served record not yet marked included | deny | `impact --for-review`; `search` or a ranked `impact`, then `review mark` `governs`/`contradicts`; `run status`; or the person naming it (an unranked `impact` only lists) |
| `Grep` whose `path` is a record | as `Read` | as `Read` |
| `Grep` whose `path` is `.openrecord/`, `decisions/`, `specs/` or a folder under them | deny | `search` |
| `Read`/`Grep` of anything else, `Glob`, `Grep` with no `path`, or an unrecognised tool or `tool_input` shape | allow | — |
| `Bash` whose command text writes into `.openrecord/` or `.claude/` (a redirect, `tee`, `sed -i`, `cp`/`mv`/`rm`, `git checkout`/`git restore`) | deny | an explanation |
| `Bash` that reads a record with `cat`, `head`, `tail`, `sed`, `awk`, `less`, `more`, `nl`, `bat`, `grep`, `egrep`, `fgrep` or `rg` | as `Read` | as `Read` |
| `Bash` that reads a folder of records (`grep -r`, `rg`, `find` on `.openrecord/`, `decisions/` or `specs/`, or a glob of records) | deny | `search` |
| `Bash` that runs a guard hook (`openrecord run guard …`, `openrecord hook …`) | deny | the hooks are Claude Code's to run |
| `Bash` that never mentions `.openrecord/` or `.claude/` | allow | — |

- **Which session reads:** the call's `session_id` (a subagent's calls carry its parent's), else
  `CLAUDE_CODE_SESSION_ID`. Its grants are the session's folder under
  [`.openrecord/.grants/`](store-layout.md#grants) in the main checkout, written by
  [`review mark`](cli-find.md#review-mark) (a search's or a ranked `impact`'s served records marked
  `governs` or `contradicts`, never at serve time), [`impact --for-review`](cli-find.md#impact-for-review)
  (what it hands over) and [`run guard prompt`](#run-guard-prompt); an
  unranked [`impact`](cli-find.md#impact-session) writes none, and its legacy `impact-<id>.json` files
  are still honoured. An open run's plan is readable by any session. An unreadable grant grants nothing.
- **Which repository judges a file:** the one the file belongs to. A file in run A's worktree needs a
  task of run A `in_progress`; the main checkout, where no run works, is always denied.
- **`Bash`:** the whole command text is scanned, including chained commands (`&&`, `||`, `;`, pipes,
  command substitution). Quoted text is scanned, except the value of a `git commit` message option
  (`-m`, `--message`). A quoted guarded path still denies. This is a pattern match, not a security
  boundary; `Bash` writes to code outside `.openrecord/` are not judged. A stream sent to `/dev/null`
  (`2>/dev/null`, `&>/dev/null`) or duplicated (`2>&1`) is not a write.
- **`Bash` reads:** each simple command of the chain is read on its own (separators inside quotes do
  not split). A reader's first argument is its pattern or script for `sed`, `awk`, `grep`, `egrep`,
  `fgrep` and `rg`, never a path. A `cd` into the store makes later relative paths store paths. A
  `for VAR in …` list is read when a reader is given `$VAR` or `${VAR}`. Segments that start with
  `git` or `openrecord` are never judged as reads (but a guard hook run by hand is denied); `ls` is a
  listing, not a read. `rg`, `find` and a recursive `grep` with no path search where the shell stands:
  after a `cd` into the store, a folder of records. Paths are cleaned first (`./`, `../`, `//`). Best
  effort, like the write check: a command that hides its paths is not caught.
- **Unreadable run state** (a corrupted `run.json`, `tasks.json` or task execution file): deny, naming
  the file.
- **stdin that is not JSON:** non-zero exit with an error.

### `run guard finish` {#run-guard-finish}

```
openrecord run guard finish
```

Runs on `Stop`. Reads `stop_hook_active` from stdin and prints Claude Code's Stop output. Never runs a
check.

| State | `stop_hook_active` | Output |
| --- | --- | --- |
| A task `in_progress` | `false` | `{"decision": "block", "reason": ...}`: close it with `run task done <run> <task>`, register a gap with `run gap add`, or say it is waiting on the person |
| A task `in_progress` | `true` | `{"systemMessage": ...}` naming the open task; the agent may stop |
| Code changed during the session that no task covers | `false` / `true` | a block naming the files / a `systemMessage` naming them |
| No task `in_progress`, or no `.openrecord/` | either | `{}` |
| Run state that cannot be read | `false` / `true` | a block naming the problem / a `systemMessage` naming it |

`Stop` does not fire when the person interrupts the agent, and fires only in the main conversation,
never in a subagent.

## `hook` {#hook}

Old names of two `run guard` commands, kept as aliases. Same input, output and behaviour.

### `hook check` {#hook-check}

```
openrecord hook check
```

Alias of [`run guard action`](#run-guard-action).

### `hook stop` {#hook-stop}

```
openrecord hook stop
```

Alias of [`run guard finish`](#run-guard-finish).
