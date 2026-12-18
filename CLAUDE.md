# open-record — rules for working in this repository

## Every session starts with the docs inventory, the glossary and the conversation skill

Before your first reply, read `.claude/skills/conversation/SKILL.md`: how to talk with the person
developing this repository (short answers, Mermaid for flows, glossary terms only). The inventory of every
document and the shared vocabulary are loaded here:

@docs/INVENTORY.md

@docs/GLOSSARY.md

`docs/INVENTORY.md` is generated: after adding, removing or re-summarising a doc (its
`<!-- summary: ... -->` line), run `go run ./tools/docsindex`. `tools/docsindex` tests fail when the
inventory is stale, a doc has no summary, or a doc uses a word the glossary lists under "Avoid".

## Read the docs before the code, and update them after every change

Before answering how something works, and before implementing, fixing or refactoring anything, read
`.claude/skills/project-docs/SKILL.md` and follow its consult steps: start at `docs/README.md` and open
source files only for what the docs do not answer. Before implementing, also read `docs/ARCHITECTURE.md`:
it says which package new code goes in and which dependencies are allowed, and it is updated in the same
commit as any change to the layout.

The docs are in English, in three folders with one job each:

- `docs/flows/` — what happens, functionally, step by step, with a Mermaid diagram;
- `docs/rationale/` — why it is this way (openrecord's own design, not openrecord decision records);
- `docs/reference/` — exact commands, flags, outputs, findings codes and file formats.

After every implementation, before its commit, follow the same skill's update steps for all three: the
reference sections the diff changed, the flows whose steps or diagram it changed, and the rationale for
any design choice it made or reversed — in the same commit, or state why no doc changes.

Why: an agent that reads code to learn the product spends most of a session rediscovering it, and docs
that are not updated with the code they describe stop being trusted. The doc tests in
`internal/cli/paths_test.go` catch a command or flag missing from `docs/reference/` — never a stale flow
or reason, which only this rule prevents.

Implement against `docs/` and the code, never against a task file. A task under `implementar/` says
what to change and why; how the product works today is only in `docs/`, and where the two disagree the
docs and the code win. A task file is deleted once it is done, because its plan goes stale as the code
moves on.

These are the repository's own development skills (`.claude/skills/`): `conversation` for how to talk
with the person, `project-docs` for the documentation, and `walkthrough` for the interactive Spanish overviews in `docs/walkthroughs/`. They are
not the product's skills (`deploy/skills/`), and this repository does not use openrecord's own store or skills
on itself yet.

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

The one exception is this repository's own project hooks, in `.claude/settings.json`, which the person
authorized on 2026-12-17: they make Claude check what it writes, as openrecord makes agents check
theirs. A project hook here:

- runs a script of this repository, never the `openrecord` binary, nor anything installed for the user;
- warns and lets the session go on (exit 0) when it cannot run — no Go, code that does not build — and
  blocks only by handing a problem back to Claude (exit 2);
- looks only at the files it is for.

Today there is one: after an edit of a case under `evals/cases/` or a simulated person under
`evals/fixtures/<fixture>/people/`, `evals/harness/lint-hook.sh` runs `eval lint` on that file (`evals/README.md#eval-lint`), with
the eval binary it builds into `.tools/bin/`. Never add hooks, permissions or settings to the user's own configuration.

## Static checks

`scripts/check.sh fast` runs, in order: `gofmt -l`, `go vet`, `golangci-lint` (linters in
`.golangci.yml`), `go mod tidy -diff` and `go mod verify`, `govulncheck` (a known vulnerability the
code reaches, in a dependency or in the Go release, fails it), `go test` (the evals' own Go tests
included), and `go test -race` over `internal/` and the architecture tests, then `eval lint` over every case file
and simulated person, with no session opened (`evals/`). The project builds with Go 1.26 (`go.mod`); run it with
`MISE_GO_VERSION=1.26.12` (1.26.11 has standard-library vulnerabilities `govulncheck` reports). `scripts/tools.sh` builds the pinned tool versions into
`.tools/bin` (inside the repository, ignored by git; nothing is installed for the user). The layering
rules are not linter configuration: `architecture_test.go` checks them, because a linter cannot express
which layer a package is in.

A finding is fixed, not silenced. A `//nolint:<linter>` is allowed only with the reason on the same
line, for code that is right as written (a deliberate best-effort `return nil`, an identity
comparison).

## Where tests run instead

- **Go tests** (`scripts/check.sh fast`): every package that can reach `protect` or `deploy` points
  `CLAUDE_CONFIG_DIR` at a temporary directory in its `TestMain` (every `e2e/<feature>/main_test.go` calls
  `harness.Main` in `e2e/harness/harness.go`; `internal/cli/main_test.go`; `internal/guard/main_test.go`).
  A new test package that runs `protect`, `deploy`, or anything else that writes user-level
  configuration, must do the same before it runs.
- **Real agent sessions — evals** (`scripts/check.sh eval <case>`): the product measured with agents,
  under `evals/`, every session always as the isolated lab user `orlab`, never as the developer.
  `evals/lab/refresh.sh` installs the locally built binary for `orlab` only, and the runner removes
  `orlab`'s own `~/.claude/settings.json` before each run; each run is recorded in the results database `evals/.data/evals.db` (local,
  ignored by git) and compared with the run before (`scripts/check.sh eval compare <case>`);
  `scripts/check.sh eval ui` serves a UI over it on 127.0.0.1 only, built inside the repository. The harness is Go, in this module (`evals/harness/`,
  `evals/cmd/eval`), built into `.tools/bin/eval` inside the repository, never for the person; it never
  imports `internal/` (`architecture_test.go`). How a case is written:
  `evals/README.md`. `tools/` is only for checks of this repository's own code. Measurements of the
  product's internal mechanisms with no agent (chunking, serving: `embedbench`, `reviewbench`) are in
  `evals/tools/`, the one part of `evals/` that may import `internal/`.
- **Manual probes**: as `orlab` (`sudo -n -u orlab ...`), or with the binary built into a scratch
  directory and `CLAUDE_CONFIG_DIR` and the project pointed at temporary directories. Clean them up
  afterwards.
- **A realistic project to probe against**: build a fixture (`evals/fixtures/README.md`) with
  `evals/harness/fixture.py build <name> --into <scratch dir>` — `shop` is a 199-record e-commerce store — and
  copy it into `orlab`'s home for a lab session. Its store is written through openrecord's own commands.

If a change ever writes outside the repository or a temporary directory, check the user's real
`~/.claude/settings.json` is untouched before calling the work done.

## Knowledge used in more than one place lives in one shared file

When the skills or subagents openrecord ships need the same knowledge in more than one place — how to
design a task, a rule two skills apply, a format several of them read — it is written once, in a file
under the shipped `deploy/_shared/` folder (installed as `_shared/` next to the skills, in whatever
directory `deploy` targets), never copied into each
skill or subagent. Every skill or subagent that needs it carries an explicit instruction to read that
file, by its path, before the step that uses it.

Why: copies drift. `openrecord-consult` kept its own explanation of how to work inside a run, and it was
wrong after issue 22 changed `run task done`, while the skill that had been updated was right.

How: never use `@path` to pull the file in from a `SKILL.md` or a `.claude/agents/*.md` body. Claude Code
documents `@` imports only for `CLAUDE.md`; in skills and subagent definitions it is undocumented, and
if it stopped working the file would silently not load. Reference it with a plain instruction to read
it, so an eval case can confirm the read in the transcript.
