<h1>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/logo/wordmark-dark.svg">
    <img src="docs/logo/wordmark-light.svg" alt="openrecord" width="360">
  </picture>
</h1>

A framework of documentation and of agentic processes. It keeps a project's durable records — **what
was chosen and why** (decisions) and **what the system does** (capability specs) — next to the code,
with a CLI that reads, writes and validates them, and it gives the agent changing that code a process to
follow.

## The idea

Code shows what a system does today; it never says why, or what it was supposed to do. That knowledge
lives in people's heads, in chat threads and in pull request descriptions, and it is gone when they are.
An agent working on the code has the same problem, faster: it rediscovers the system every session and
cannot tell a deliberate choice from an accident.

openrecord makes that knowledge a first-class part of the repository:

- **Records are the desired state; the code is the actual state.** A decision says what was chosen and
  why; a spec says what the system must do. Each is filed under the surface it governs, so the records
  that apply to a file can be found from the file.
- **Nothing invalid lands.** Every write goes through the CLI, which checks it on the way in; every
  record carries an integrity hash, so a hand edit is detected rather than trusted.
- **Code is implemented against the records.** Work happens in runs: a run takes records to implement,
  splits them into tasks, and each task closes only when the checks the records name pass. What is
  implemented, and what has drifted since, is computed from that history.
- **A framework that never decides.** openrecord is a framework of documentation and of agentic
  processes: it gives the agent a process and enforces it, but it runs inside the agent's own harness
  (Claude Code), asks models only to find records (`search`, `impact --for-review`), and every judgement is prose a
  person or an agent writes. Every command answers in JSON, because the first reader is an agent.

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/franwerner/open-record/master/scripts/install.sh | bash
```

It installs to `~/.local/bin` (set `INSTALL_DIR` to change it, `VERSION=v0.1.0` to pin a release), and
installs nothing else; `search` needs an `OPENROUTER_API_KEY`. Other ways to install, and what `search`
needs: [installing](docs/reference/README.md#install).

## A first look

```bash
openrecord component add api --path src/api \
  --title "API" --description "The HTTP surface. Descend here if you touch endpoints."
openrecord component owners src/api/handlers/user.go     # which surface governs this file
openrecord search --for decisions/api --literal "rate limit" \
  --context "adding a per-user rate limit"              # the records that apply to this work
openrecord validate                                      # is the store still sound
```

## Where to read next

| You want to | Read |
| --- | --- |
| See what happens, step by step, when you or an agent use openrecord | [docs/flows/](docs/flows/README.md) |
| Understand why it is designed this way | [docs/rationale/](docs/rationale/README.md) |
| Look up a command, flag, output or file format | [docs/reference/](docs/reference/README.md) |
| Work on openrecord's own code | [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) and [CLAUDE.md](CLAUDE.md) |

Start at [docs/README.md](docs/README.md) if you are not sure.

## Building

Go 1.26:

```bash
go build ./cmd/openrecord
scripts/check.sh fast    # formatting, vet, linters, vulnerabilities, tests
```
