# open-record — rules for working in this repository

## Never install or configure openrecord for the user running the session

The developer's own account is not a test environment. Never, from this repository:

- install the `openrecord` binary for the current user (`scripts/install.sh`, `go install`, copying it
  into `~/.local/bin` or anywhere on the user's `PATH`);
- run `openrecord protect`, `openrecord deploy` with no path (it defaults to `~/.claude`), or anything
  else that writes Claude Code configuration, against the user's real files: `~/.claude/settings.json`,
  `~/.claude/skills/`, `~/.claude/agents/`, `~/.claude/_shared/`, or this repository's own
  `.claude/settings.json`;
- add hooks, permissions, sandbox settings, environment variables or shell profile lines for the
  current user.

Why: `protect` writes the user-level Claude Code settings too, and `deploy` writes the user's
`~/.claude` unless given another path. A test run once wrote the `run guard`
hooks into the developer's real `~/.claude/settings.json`, and every session afterwards failed its
hooks with `openrecord: command not found`.

## Where tests run instead

- **Go tests** (`scripts/check.sh fast`): every package that can reach `protect` or `deploy` points
  `CLAUDE_CONFIG_DIR` at a temporary directory in its `TestMain` (`e2e/harness_test.go`,
  `internal/cli/main_test.go`). A new test package that runs `protect`, `deploy`, or anything else
  that writes user-level configuration, must do the same before it runs.
- **Real agent sessions** (`scripts/check.sh ai <scenario>`): always as the isolated lab user `orlab`,
  never as the developer. `e2e-ai/lab/refresh.sh` installs the locally built binary for `orlab` only, and
  `e2e-ai/run.sh` resets `orlab`'s own Claude Code settings before each scenario.
- **Manual probes**: as `orlab` (`sudo -n -u orlab ...`), or with the binary built into a scratch
  directory and `CLAUDE_CONFIG_DIR` and the project pointed at temporary directories. Clean them up
  afterwards.

If a change ever writes outside the repository or a temporary directory, check the user's real
`~/.claude/settings.json` is untouched before calling the work done.

## Knowledge used in more than one place lives in one shared file

When the skills or subagents openrecord ships need the same knowledge in more than one place — how to
design a task, a rule two skills apply, a format several of them read — it is written once, in a file
under the shipped `_shared/` folder (emitted to the project's `.claude/_shared/`), never copied into each
skill or subagent. Every skill or subagent that needs it carries an explicit instruction to read that
file, by its path, before the step that uses it.

Why: copies drift. `openrecord-consult` kept its own explanation of how to work inside a run, and it was
wrong after issue 22 changed `run task done`, while the skill that had been updated was right.

How: never use `@path` to pull the file in from a `SKILL.md` or a `.claude/agents/*.md` body. Claude Code
documents `@` imports only for `CLAUDE.md`; in skills and subagent definitions it is undocumented, and
if it stopped working the file would silently not load. Reference it with a plain instruction to read
it, so a lab scenario can confirm the read in the transcript.
