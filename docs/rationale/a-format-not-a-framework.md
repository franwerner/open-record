# Why openrecord is a format, not a framework

## Context

A project needs a durable place for two things: what was chosen and why, and what the system does.
Agents are the main readers of that place, and much of what surrounds it — deciding what a record should
say, whether a change is governed by one, when to write one at all — needs judgement. A tool that tried
to make those judgements would need a judgement-making model of its own.

## Decision

openrecord is three layers, and the tool is only the bottom two:

1. **The format** — a directory layout, two kinds of document and what each frontmatter carries.
   Documents, no code.
2. **The CLI** — mechanical tools over the format: navigating, writing, validating, searching,
   rendering. Deterministic, with no opinion about *when* any of it should happen.
3. **Skills and search** — guidance on top: how to populate a store, how to reconstruct records from
   existing code, when to write one at all.

Everything the binary does is deterministic. Anything that needs judgement is a document a host's agent
reads, never something the binary decides. The binary validates the prose of a record but never authors
it: the *why* of a decision is not something a binary can produce, and a tool that tried would be
inventing.

Because the primary consumer is an agent, machine-readable JSON on stdout is the default and the human
view is the flag.

Every write enters the store through the binary, and the same check engine that validates the store also
runs on the way in. A malformed record cannot exist because it can never be written: several of
`validate`'s findings stop being things found later and become things that cannot happen.

There is no `init` command: the first component declared creates everything the store needs, so a
command whose only job is writing an empty file earns nothing.

## Alternatives considered

- **An agent framework that decides what governs a piece of work.** Rejected: it would need its own
  judgement-making model and would stop being a tool about a format. The one place models run is
  `search`, and neither model there decides anything (see
  [search-needs-qmd-and-jev.md](search-needs-qmd-and-jev.md)).
- **Human-readable output by default.** Rejected because the main reader is an agent.
- **Hand-written records validated afterwards.** Rejected in favour of validate-then-persist: validating
  only after the fact leaves a window in which a malformed record exists and is read.

## Consequences

- The skills, and the subagents the implementing skill launches, ship inside the binary but are not part
  of the format or the tooling. Strip them and the format and the CLI still work.
- openrecord takes no position on who may write a record or when: there is no role vocabulary, and the
  commands are mechanical actions a consumer calls.
- `validate` can check that a record is well-formed, never that it is still true of the code. Judging
  that is reading, not linting.
- Every write has to go through the binary, which is what makes guarding the store possible (see
  [the-guard-blocks-agents.md](the-guard-blocks-agents.md)).

## Related

- [two-kinds-of-record.md](two-kinds-of-record.md)
- [Write a record](../flows/write-a-record.md)
- [Set up a project](../flows/set-up-a-project.md)
- [Command reference](../reference/README.md)
