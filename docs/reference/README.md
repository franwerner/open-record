# Reference

Exact facts about `openrecord`: commands, arguments, flags, outputs, exit codes, finding codes, file
formats and the store layout. The reasons behind them are in [`../rationale/`](../rationale/); the
journeys that use them are in [`../flows/`](../flows/).

## Global rules {#principles}

### Invocation

```
openrecord [--repo DIR] <command> [arguments]
openrecord <command> --help
```

- `openrecord` with no arguments, `--help`, `-h` or `help` prints the command overview and exits `0`.
- `openrecord <command> --help` prints that command's usage line and flags.
- `--repo DIR` is the one global flag. It may appear anywhere on the command line, as `--repo DIR` or
  `--repo=DIR`. See [The repository](#the-repository).
- There is no `init` command. The first [`component add`](cli-store.md#component-add) creates the store.

### Output

- Every command writes JSON to stdout, except [`diagram`](cli-find.md#diagram) (raw Mermaid) and
  [`review open`](cli-find.md#review-open) (the document or record itself). [`qmd install`](cli-find.md#qmd-install)
  streams its build output to stderr and prints its JSON report on stdout.
- A failure is reported as one finding, as JSON, on stderr:

```json
{ "code": "usage", "severity": "error", "message": "..." }
```

- A finding always has `code`, `severity` (`error` or `warning`) and `message`, and `path` when it
  points at a file. The codes are listed in [`cli-store.md#finding-codes`](cli-store.md#finding-codes).
- Commands that report validation findings as their result (`validate`, a refused `record write`,
  a refused `impact`, ...) print them on stdout under `findings`.

### Exit codes

| Exit | Meaning |
| --- | --- |
| `0` | Success. |
| `1` | The command ran and failed: the store has an error, a check failed, a refusal, or the command itself rejected its flags or arguments (a `usage` finding). |
| `2` | Usage error caught before a command runs: an unknown command, a bad global flag (`--repo`), a malformed `.openrecord/.env`; and `impact` given a path that is not a record (`record-not-found`). |

Commands with their own exit-code rules say so in their section ([`validate`](cli-store.md#validate),
[`impact`](cli-find.md#impact), [`check run`](cli-verify.md#check-run),
[`sandbox run`](cli-verify.md#sandbox-run), [`review status`](cli-find.md#review-status),
[`jev status`](cli-find.md#jev-status)).

### Writes go through the binary

Every command that writes to `.openrecord/` runs the same checks `validate` runs before it writes, and
writes nothing when an `error` finding results. Every JSON file it writes carries an integrity `hash`
([`store-layout.md#hash`](store-layout.md#hash)); every record carries a `body-hash`
([`record-decision.md#body-hash`](record-decision.md#body-hash)). A writer refuses, leaving the file
untouched, when the existing file's hash does not match. Why:
[`../rationale/integrity-hashes.md`](../rationale/integrity-hashes.md).

### Project environment

Every runnable command first loads `.openrecord/.env` (in the main checkout). Grammar and precedence:
[`store-layout.md#env`](store-layout.md#env).

## The repository {#the-repository}

The repository a command works on is resolved as follows:

1. `--repo DIR`, when given, is used exactly as given.
2. Otherwise the command walks up from the working directory to the nearest directory that holds
   `.openrecord/`.
3. The walk stops at the root of the git repository the working directory is in; it never finds a store
   above that root.
4. With no store found, the working directory itself is the repository.

`.openrecord/` has two roots:

| Part | Contents | Read from |
| --- | --- | --- |
| Versioned | records, `INDEX.md` files, `components.json`, `actors.json`, `checks.json`, `sandbox.json`, `workspace.json`, `compliance/` | The repository resolved above (in a git worktree, the worktree itself). |
| Ignored by git | `runs/`, `.searches/`, `.env` | The **main checkout** of the same git repository (`git rev-parse --git-common-dir`), from any worktree. |
| Ignored by git | `.qmd/` (the project's qmd index) | The repository resolved above. |

Outside a git worktree both roots are the same directory. Layout:
[`store-layout.md`](store-layout.md). Why:
[`../rationale/finding-and-splitting-the-store.md`](../rationale/finding-and-splitting-the-store.md).

## Installing {#install}

| Way | Command |
| --- | --- |
| Install script | `curl -fsSL https://raw.githubusercontent.com/franwerner/open-record/master/scripts/install.sh \| bash` |
| Go toolchain (Go 1.26) | `go install github.com/franwerner/open-record/cmd/openrecord@latest` |
| Release archive | download it from [Releases](https://github.com/franwerner/open-record/releases) and put the binary on the `PATH` |

- The script installs to `~/.local/bin`; `INSTALL_DIR` changes that, and `VERSION=v0.1.0` pins a release.
- It also installs qmd, which `search` requires, with no prompt; if npm is not on the `PATH` that step is
  skipped with a warning, and [`qmd install`](cli-find.md#qmd-install) does it later.
- `search` also needs `OPENROUTER_API_KEY` for the ranking model:
  [`jev status`](cli-find.md#jev-status).

## Commands

| Command | What it does | Reference |
| --- | --- | --- |
| `map` | Navigate the store, one level at a time. | [cli-store.md#map](cli-store.md#map) |
| `component add` | Declare a surface and create its folder. | [cli-store.md#component-add](cli-store.md#component-add) |
| `component edit` | Replace a component's title and/or description. | [cli-store.md#component-edit](cli-store.md#component-edit) |
| `component remove` | Remove a surface, when nothing references it. | [cli-store.md#component-remove](cli-store.md#component-remove) |
| `component owners` | Report which component owns a repository path. | [cli-store.md#component-owners](cli-store.md#component-owners) |
| `actor add` | Declare an actor. | [cli-store.md#actor-add](cli-store.md#actor-add) |
| `actor edit` | Replace an actor's kind, description and/or aliases. | [cli-store.md#actor-edit](cli-store.md#actor-edit) |
| `actor remove` | Remove an actor, when nothing references it. | [cli-store.md#actor-remove](cli-store.md#actor-remove) |
| `level add` | Create a concern or subgroup folder with its `INDEX.md`. | [cli-store.md#level-add](cli-store.md#level-add) |
| `record write` | Write a record whole, validating before it lands. | [cli-store.md#record-write](cli-store.md#record-write) |
| `record edit` | Replace one section or frontmatter fields, revalidating the whole file. | [cli-store.md#record-edit](cli-store.md#record-edit) |
| `validate` | Check a coordinate is well-formed, recursively. | [cli-store.md#validate](cli-store.md#validate) |
| `concerns` | Query the concerns catalogue: every concern, one concern, or one topic. | [cli-store.md#concerns](cli-store.md#concerns) |
| `verification` | Query the verification catalogue: the vocabulary and keys, one gate, or one entry. | [cli-store.md#verification](cli-store.md#verification) |
| `version` | Print the build and the store format it understands. | [cli-store.md#version](cli-store.md#version) |
| `impact` | A record's neighbourhood, or which records govern a set of files. | [cli-find.md#impact](cli-find.md#impact) |
| `grep` | Literal search, scoped to a coordinate. | [cli-find.md#grep](cli-find.md#grep) |
| `search` | Rank every scoped record against a context, and store the result. | [cli-find.md#search](cli-find.md#search) |
| `review open` | Print a stored search's record and mark it opened. | [cli-find.md#review-open](cli-find.md#review-open) |
| `review mark` | Store a verdict for an opened record. | [cli-find.md#review-mark](cli-find.md#review-mark) |
| `review status` | Report each served record's verdict and whether the search is complete. | [cli-find.md#review-status](cli-find.md#review-status) |
| `diagram` | Emit a spec as Mermaid on stdout. | [cli-find.md#diagram](cli-find.md#diagram) |
| `qmd status` | Whether qmd is installed and usable, and the collections this project needs. | [cli-find.md#qmd-status](cli-find.md#qmd-status) |
| `qmd install` | Install qmd. | [cli-find.md#qmd-install](cli-find.md#qmd-install) |
| `qmd index` | Register and embed this project's collections. | [cli-find.md#qmd-index](cli-find.md#qmd-index) |
| `jev status` | Whether the Jev key is present and the endpoint is reachable. | [cli-find.md#jev-status](cli-find.md#jev-status) |
| `check add` | Declare a check. | [cli-verify.md#check-add](cli-verify.md#check-add) |
| `check remove` | Remove a check. | [cli-verify.md#check-remove](cli-verify.md#check-remove) |
| `check run` | Run a check, or every check covering a set of files. | [cli-verify.md#check-run](cli-verify.md#check-run) |
| `sandbox add` | Declare a sandbox. | [cli-verify.md#sandbox-add](cli-verify.md#sandbox-add) |
| `sandbox edit` | Replace any field of a sandbox except its id. | [cli-verify.md#sandbox-edit](cli-verify.md#sandbox-edit) |
| `sandbox remove` | Remove a sandbox, when no check needs it. | [cli-verify.md#sandbox-remove](cli-verify.md#sandbox-remove) |
| `sandbox run` | Run a sandbox's lifecycle, or every sandbox a set of files calls for. | [cli-verify.md#sandbox-run](cli-verify.md#sandbox-run) |
| `compliance status` | Report every record's compliance state. | [cli-verify.md#compliance-status](cli-verify.md#compliance-status) |
| `run start` | Open a run and compute its plan, in a worktree of its own. | [cli-run.md#run-start](cli-run.md#run-start) |
| `run close` | End a finished run. | [cli-run.md#run-close](cli-run.md#run-close) |
| `run abandon` | Discard a run. | [cli-run.md#run-abandon](cli-run.md#run-abandon) |
| `run status` | Report a run's state, its tasks and drift. | [cli-run.md#run-status](cli-run.md#run-status) |
| `run list` | List every run. | [cli-run.md#run-list](cli-run.md#run-list) |
| `run roadmap` | Order what is left to implement in waves. | [cli-run.md#run-roadmap](cli-run.md#run-roadmap) |
| `run tasks set` | Validate and save a run's task list. | [cli-run.md#run-tasks-set](cli-run.md#run-tasks-set) |
| `run task start` | Move a pending task to `in_progress`. | [cli-run.md#run-task-start](cli-run.md#run-task-start) |
| `run task done` | Run the task's checks and mark it done. | [cli-run.md#run-task-done](cli-run.md#run-task-done) |
| `run gaps` | List every open gap, across every run. | [cli-run.md#run-gaps](cli-run.md#run-gaps) |
| `run gap add` | Register a gap. | [cli-run.md#run-gap-add](cli-run.md#run-gap-add) |
| `run gap resolve` | Resolve a gap with an accepted record. | [cli-run.md#run-gap-resolve](cli-run.md#run-gap-resolve) |
| `workspace prepare add` | Append a command that prepares a run's worktree. | [cli-run.md#workspace-prepare-add](cli-run.md#workspace-prepare-add) |
| `workspace prepare remove` | Remove a prepare command. | [cli-run.md#workspace-prepare-remove](cli-run.md#workspace-prepare-remove) |
| `deploy` | Install the bundled skills, subagents and shared files into a Claude Code configuration directory. | [cli-claude-code.md#deploy](cli-claude-code.md#deploy) |
| `protect` | Install a project's Claude Code write guard. | [cli-claude-code.md#protect](cli-claude-code.md#protect) |
| `run guard start` | `SessionStart` hook: take the session's photo. | [cli-claude-code.md#run-guard-start](cli-claude-code.md#run-guard-start) |
| `run guard action` | `PreToolUse` hook: allow or deny a tool call. | [cli-claude-code.md#run-guard-action](cli-claude-code.md#run-guard-action) |
| `run guard finish` | `Stop` hook: block once while a task is in progress. | [cli-claude-code.md#run-guard-finish](cli-claude-code.md#run-guard-finish) |
| `hook check` | Alias of `run guard action`. | [cli-claude-code.md#hook-check](cli-claude-code.md#hook-check) |
| `hook stop` | Alias of `run guard finish`. | [cli-claude-code.md#hook-stop](cli-claude-code.md#hook-stop) |

## Files in this folder

| File | Holds |
| --- | --- |
| [store-layout.md](store-layout.md) | The `.openrecord/` tree, every JSON file's format, the integrity `hash`, compliance files, run files, `.env`. |
| [record-decision.md](record-decision.md) | Decision record path, frontmatter, relations, body, `@actor:` mentions and `@record:` annotations. |
| [record-spec.md](record-spec.md) | Capability spec path, the five types, frontmatter, body sections, scenarios, `VERIFIED-IN`, anchors, diagrams. |
| [cli-store.md](cli-store.md) | Navigating and writing the store: `map`, `component`, `actor`, `level`, `record`, `validate`, `concerns`, `verification`, `version`, and every finding code. |
| [cli-find.md](cli-find.md) | Finding what governs a change: `impact`, `grep`, `search`, `review`, `diagram`, `qmd`, `jev`. |
| [cli-verify.md](cli-verify.md) | Checking records still hold: `check`, `sandbox`, `compliance`. |
| [cli-run.md](cli-run.md) | Implementing under a run: `run` and `workspace`. |
| [cli-claude-code.md](cli-claude-code.md) | Claude Code integration: `deploy`, `protect`, `run guard`, `hook`. |
