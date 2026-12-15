# Guard a session

<!-- summary: What the guard does in every Claude Code session of a protected project: what it blocks and what it detects. -->

You are in this flow in every Claude Code session on a project where `protect` has been run. The store
is only trustworthy because the binary validates before it writes, and code changes are only accounted
for because they go through runs; the guard is what keeps an agent inside both rules. Against an agent
it is a real block, enforced before the write happens. Against a person editing by hand it is detection
after the fact, through the integrity hashes `validate` checks.

## Flow

```mermaid
flowchart TD
    SS["Session starts: run guard start takes the session's photo"] --> TC["The agent attempts a tool call"]
    TC --> GA{"run guard action: what is it?"}
    GA --> |"Reading a record"| R{"Did an openrecord command or the person hand it to this session, or is it in an open run's plan?"}
    R --> |"Yes"| AL["Allowed"]
    R --> |"No, or a whole folder of records"| DR["Denied, naming openrecord search"]
    GA --> |"Any other read, or a tool it does not recognise"| AL
    GA --> |"An edit under .openrecord/ or .claude/"| DS["Denied, naming the openrecord command to use instead"]
    GA --> |"An edit to code in a repository with a store"| T{"Is a task of this repository's run in progress?"}
    T --> |"No"| DN["Denied, explaining how to open a run"]
    T --> |"Yes, and the file configures a check"| DC["Denied: a check's configuration is a person's to change"]
    T --> |"Yes"| AL
    GA --> |"A shell command that looks like a write into the store"| DB["Denied, with an explanation"]
    AL --> TC
    TC --> END["The agent ends its turn: run guard finish"]
    END --> O{"A task left in progress, or code changed that no task covers?"}
    O --> |"No"| STOP["The agent stops"]
    O --> |"Yes, first time"| BL["Blocked once: close the task, raise a gap, or say it waits on the person"]
    BL --> TC
    O --> |"Yes, already reminded"| MSG["The agent stops; the person is told what was left"]
```

### What `protect` installs

`protect` writes the project's Claude Code settings so that an agent cannot write the store, or the
agent's own configuration, except by running `openrecord`: an edit-permission deny on both folders, and
an operating-system sandbox that blocks writes there from any command except the binary itself. It adds
four hooks — at session start, on every message the person sends, before every tool call, and when
the agent ends a turn — and lets
commands reach the folder where run worktrees live. Because Claude Code does not load a project's
settings when a session starts in a subdirectory, it also writes the part that is safe for every
project into the user's own settings: the hooks and a deny on any store. Running it again changes
nothing; anything already in the settings is kept. Exact syntax and every setting it writes:
[`protect`](../reference/cli-claude-code.md#protect).

On Linux and WSL2 the sandbox needs `bubblewrap` and `socat`; without them Claude Code refuses to start
with this configuration rather than running unguarded.

### 1. The session's photo (`run guard start`)

When a session starts, openrecord records the repository's current commit and every file already
changed, with a fingerprint of each. Later, that is what tells "changed during this session" apart from
"already like that", however the agent changed it — with a file tool or a shell command. A session keeps
its first photo across resumes and compactions; subagents share it. The photo waits until the session's
first run or task start takes it into that run. Exact syntax:
[`run guard start`](../reference/cli-claude-code.md#run-guard-start).

### 2. Every tool call is judged (`run guard action`)

Before each tool call, openrecord decides:

- **Reading a record** — allowed only when an openrecord command handed that record to this session:
  a search's (or a ranked `impact`'s) served records once `review mark` marked them `governs` or
  `contradicts`, what an `impact` for review handed over, a record the person named by its path in a message (`run guard prompt`, on every
  message), or a record in an open run's plan (any session may read those). An unranked `impact` only
  lists records; it hands none over. Otherwise denied, naming `openrecord search`. Searching a whole folder of records
  directly is always denied: that is what `search` is for. Subagents share their session's grants.
- **Any other read** — always allowed, as is any tool it does not recognise: an index, the store's
  JSON files, and listing file names are not record reads.
- **Editing the store** — denied, and the reason names the command that writes that file: a component
  goes through `component add`, a record through `record write`, and so on. Editing the agent's own
  configuration is denied too; `protect` and `deploy` install it.
- **Editing code** — judged by the repository the file belongs to, not where the session started. It is
  allowed only while a task of **that** repository's run is in progress; the main checkout, where no
  run works, is always denied. The reason spells out how to open a run. Even with a task in progress, a
  file a check names as its configuration is denied: a task fixes what a check reports, it never
  loosens the check.
- **A shell command** — scanned in full for anything that looks like a direct write into the store or
  the agent's configuration, and denied with an explanation if so. This is a best-effort message, not
  the barrier; the sandbox is. A commit message is the one quoted text it never treats as a write, and
  a stream sent to `/dev/null` or onto another stream is not a write. A shell command that reads a
  record (`cat`, `sed`, `grep`… on it, also after a `cd` into the store or through a `for` loop) is
  judged like any other read, and one that searches a whole folder of records (`grep -r`, `find`, a
  glob) is denied; `git` and `openrecord` themselves are never judged, except that running one of the
  guard's own hooks by hand is denied: only Claude Code runs them.

Files outside the repository, and repositories with no store, are never gated. Run state that cannot be
read denies, naming the file, rather than guessing. Exact syntax:
[`run guard action`](../reference/cli-claude-code.md#run-guard-action).

### 3. The end of a turn (`run guard finish`)

When the agent ends a turn, openrecord checks two things: whether a run task is still in progress, and
whether the session changed code that no task covers. Either one blocks the agent **once**, telling it
to close the task, raise a gap, or say it is waiting on the person. If the agent ends its turn again, it
is let go and the person is told what was left open — blocking again would trap an agent that only
wanted to ask a question. It never runs a check; finishing a task is the only place checks run. Exact
syntax: [`run guard finish`](../reference/cli-claude-code.md#run-guard-finish).

### What the guard does not stop

- **A person.** Someone with the files open in an editor can always change them. The record's body
  hash, or the JSON file's integrity hash, no longer matches, and `validate` — in a pre-commit hook or
  CI — reports it. See [check a record is still true](check-a-record-is-still-true.md).
- **A disguised shell write into code.** The file-tool rules are a real barrier; a shell command that
  writes code is not seen by them. Such a change is still caught as "changed with no task" at the end of
  the turn and when the next task starts.
- **A session started in a subdirectory** has no sandbox, so a disguised shell write into the store is
  caught only by the pattern scan, and afterwards by the integrity hash.

Restoring a store file with git, or switching a branch that touches it, is a person's action: the agent
is blocked from it like any other write.

## Related

- Installed by: [Set up a project](set-up-a-project.md).
- What it pushes the agent into: [Implement under a run](implement-under-a-run.md).
- What catches a person instead: [Check a record is still true](check-a-record-is-still-true.md).
- Why: [The guard blocks agents](../rationale/the-guard-blocks-agents.md),
  [Integrity hashes](../rationale/integrity-hashes.md), [Runs](../rationale/runs.md).
- Exact data: [Claude Code commands](../reference/cli-claude-code.md).
