# Why openrecord blocks an agent's writes but only detects a person's

<!-- summary: Why openrecord blocks an agent's writes but only detects a person's. -->

## Context

The store is trustworthy only because the binary validates before it writes and refuses when something
fails. If anyone can edit those files directly, that guarantee stops meaning anything. Two kinds of actor
can write: a person, who always has direct filesystem access, and an AI agent, whose tool calls pass
through a harness that can be configured.

## Decision

Two actors, two defences, and neither substitutes for the other:

| Against | Mechanism | What it guarantees |
| --- | --- | --- |
| An AI agent (Claude Code) | Permissions, a process sandbox and hooks | A real block, enforced by the operating system |
| A person editing by hand | The integrity hashes `validate` checks | Detection after the fact, never a block |

The guard is built **for Claude Code specifically**, because it is the only agent where every layer this
needs is documented. It is layered:

- **Permission deny rules** on the store and on the agent's own configuration, anchored at the project
  root rather than at wherever the session started. No permission mode skips a deny rule.
- **The process sandbox**, which blocks a write at the operating-system level, including from a subprocess
  a script launches. It must fail closed: if the sandbox cannot start, the agent refuses to start rather
  than silently running unguarded, and the agent cannot ask to retry a blocked command outside it. Only
  the openrecord binary itself is let out, with its arguments, never a wider pattern.
- **Hooks.** For the store the hook is not the barrier — the deny rules and the sandbox are — it gives the
  agent, and whoever reads the transcript, the matching openrecord command instead of a bare rejection.
  For code outside the store it is the barrier: it denies an edit with no run task in progress. It is
  also the barrier for reading a record nothing handed to the session
  ([reads-go-through-openrecord.md](reads-go-through-openrecord.md)). Other
  hooks make sure a task is never left in progress without someone being told, and give every session a
  snapshot its changes are judged against.
- **The run worktrees' directory** is allowed for writes, so a session started in the main checkout can
  build and test inside a run's worktree.

Part of the guard is also written to the user's own settings, because Claude Code does not load a
project's settings when a session starts in a subdirectory, which would leave every layer off. Only what is
safe for every project the user opens goes there: the hooks, which decide nothing outside a repository with
a store, and an absolute deny on store paths. Never the sandbox and never a deny on the agent's
configuration: both would reach every project.

Installing the guard preserves whatever the settings already hold and is idempotent: running it twice
produces identical output.

**Git is not let out of the sandbox.** Restoring a file or switching a branch that touches the store is a
human action, not the agent's.

## Alternatives considered

- **Detection only, for agents too.** Rejected: an agent can genuinely be stopped before it writes, so it
  should be.
- **Blocking people.** Not possible: a person with filesystem access can always open a file in an editor;
  validation in a pre-commit hook or CI notices instead.
- **A guard for every agent.** Rejected: only Claude Code documents every layer the guard needs.
- **A wider sandbox exception.** Rejected: a call leaves the sandbox only when every command in it is the
  binary, so nothing can ride along with it.
- **Installing the sandbox at user level.** Rejected: it would reach every project the user opens.

## Consequences

- Linux and WSL2 need extra system packages for the sandbox to start, and the agent will not start
  without them.
- The agent cannot restore store files with git; a person does.
- A session started in a subdirectory has no sandbox, so a disguised shell write into the store is caught
  only by the hook's pattern match and afterwards by the integrity hash. This is a known gap.
- Editing code outside a run task is denied for the agent, which ties the guard to runs.

## Related

- [integrity-hashes.md](integrity-hashes.md)
- [runs.md](runs.md)
- [Guard a session](../flows/guard-a-session.md)
- [`protect`](../reference/cli-claude-code.md#protect),
  [`run guard action`](../reference/cli-claude-code.md#run-guard-action)
