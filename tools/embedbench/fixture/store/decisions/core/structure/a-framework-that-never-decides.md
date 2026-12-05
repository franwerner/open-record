---
title: A framework that never decides
description: openrecord gives the agent a process and enforces it, but no model of its own decides anything; every judgement is prose a person or an agent writes.
status: accepted
body-hash: 28f1757249c64ae4c0e07e304ee2d289e36d032ea95a8247f7940300c8b5aaa2
---

## Context

A project needs a durable place for two things: what was chosen and why, and what the system does. Agents
are the main readers of that place, and they are also the ones changing the code it describes. Two
problems follow. Much of the work around records — what a record should say, whether a change is
governed by one, when to write one at all — needs judgement. And an agent left alone edits code without
checking what governs it, and writes records nobody verified.

"Harness" already names the runtime an agent runs in: Claude Code, Codex. openrecord runs *inside* that
harness, so the word would put it at the wrong level. "Agent framework" usually names a library that
runs the agent's loop and calls the model. openrecord does neither.

## Decision

openrecord is a **framework of documentation and of agentic processes**, built so that it never makes a
judgement itself.

- **Documentation.** A format — a directory layout, two kinds of record, what each frontmatter carries —
  and a CLI over it: navigating, writing, validating, searching, rendering. Every write enters through the
  binary, and the same check engine that validates the store runs on the way in, so a malformed record
  can never be written.
- **Agentic processes.** How an agent works with that documentation: implementation goes through runs
  split into tasks, with gaps when a decision is missing; the guard, installed by `protect`, makes code
  edits and store writes go through that process; the skills and subagents `deploy` installs tell the
  agent how to set up a store, find what governs a change, write a record and implement one.
- **It never decides.** The binary runs no agent and calls no model, except the ranking step in `search`,
  which only orders records and decides nothing (see
  [search-needs-qmd-and-jev.md](search-needs-qmd-and-jev.md)). Every judgement — the *why* of a decision,
  whether a change contradicts a record, what to implement next — is written by the agent or a person.
  The binary validates that prose, enforces the process, and records what happened; it never authors any
  of it.

Because the main consumer is an agent, machine-readable JSON on stdout is the default and the human view
is the flag. There is no `init` command: the first component declared creates everything the store
needs.

## Alternatives

- **A format and a CLI only, with skills as optional guidance.** What openrecord started as. Rejected as
  it grew: without a process an agent skips the records, and without a guard nothing makes it follow
  one.
- **An agent framework that runs the loop and decides what governs a piece of work.** Rejected: it would
  need a judgement-making model of its own and would replace the agent the project already uses.
- **Hand-written records validated afterwards.** Rejected in favour of validate-then-persist: validating
  only after the fact leaves a window in which a malformed record exists and is read.

## Consequences

- openrecord takes a position on *when* code may change: only inside a run's task. The guard enforces it
  (see [the-guard-blocks-agents.md](the-guard-blocks-agents.md) and [runs.md](runs.md)).
- It takes no position on *who* writes a record: there is no role vocabulary, and a person and an agent
  use the same commands.
- The documentation half works on its own: a store can be written, validated and searched with no skill
  deployed and no guard installed. The process half needs a host agent to run it.
- `validate` can check that a record is well-formed, never that it is still true of the code. Judging that
  is reading, not linting; runs record what was implemented, and compliance is computed from that
  history (see [compliance-is-computed.md](compliance-is-computed.md)).
