# openrecord documentation

<!-- summary: What openrecord is, and the map of the docs: flows, rationale, reference, walkthroughs. -->

openrecord is a framework of documentation and of agentic processes. It keeps a project's durable records
— **what was chosen and why** (decision records) and **what the system does** (capability specs) — with a
CLI that reads, writes and validates them, and it gives the agent working on the code a process to follow:
runs, tasks and gaps, a guard that enforces them, and skills that explain them. It never decides anything
itself: it runs inside the agent's own harness (Claude Code), `search` is the one place a model runs, and
every judgement is prose a person or an agent writes.

The documentation is split by the question you are asking:

| You want to know | Read | Start at |
| --- | --- | --- |
| What happens, step by step, when you or an agent use openrecord | **Flows** | [`flows/`](flows/README.md) |
| Why openrecord is designed this way | **Rationale** | [`rationale/`](rationale/README.md) |
| The exact command, flag, output, finding code or file format | **Reference** | [`reference/`](reference/README.md) |

The logo, its files and how to use it are in [`logo/`](logo/README.md).

Every document in one line each is in [`INVENTORY.md`](INVENTORY.md); the shared vocabulary, one term per
concept, is in [`GLOSSARY.md`](GLOSSARY.md).

How the code itself is organised — layers, dependency rules, where new code goes — is in
[`ARCHITECTURE.md`](ARCHITECTURE.md).

A flow never repeats syntax: it links to the reference. A reference never argues: it links to the
rationale. One fact lives in one place.

## Flows

- [Set up a project](flows/set-up-a-project.md)
- [Write a record](flows/write-a-record.md)
- [Find what governs a change](flows/find-what-governs-a-change.md)
- [Answer a question from the records](flows/answer-a-question.md)
- [Implement under a run](flows/implement-under-a-run.md)
- [Guard an agent session](flows/guard-a-session.md)
- [Check a record is still true](flows/check-a-record-is-still-true.md)

## Rationale

- [A framework that never decides](rationale/a-framework-that-never-decides.md)
- [Two kinds of record](rationale/two-kinds-of-record.md)
- [Finding and splitting the store](rationale/finding-and-splitting-the-store.md)
- [Integrity hashes](rationale/integrity-hashes.md)
- [Checks and sandbox registries](rationale/checks-and-sandbox-registries.md)
- [Annotations are comments](rationale/annotations-are-comments.md)
- [Compliance is computed](rationale/compliance-is-computed.md)
- [Runs](rationale/runs.md)
- [The guard blocks agents](rationale/the-guard-blocks-agents.md)
- [Search needs embeddings and Jev](rationale/search-needs-embeddings-and-jev.md)
- [Layered by feature](rationale/layered-by-feature.md)
- [Catalogues are data queried by command](rationale/catalogues-ship-in-the-binary.md)
- [Deploy remembers what it wrote](rationale/deploy-remembers-what-it-wrote.md)

## Reference

- [Global rules and every command](reference/README.md)
- [Store layout](reference/store-layout.md)
- [Decision record format](reference/record-decision.md) and [capability spec format](reference/record-spec.md)
- Commands: [store](reference/cli-store.md), [find](reference/cli-find.md),
  [verify](reference/cli-verify.md), [run](reference/cli-run.md),
  [Claude Code integration](reference/cli-claude-code.md)

## Catalogues

The concerns and verification catalogues are data inside the binary, queried with
[`openrecord concerns`](reference/cli-store.md#concerns) and
[`openrecord verification`](reference/cli-store.md#verification).

## Walkthroughs

Interactive Spanish overviews of the whole system: [`walkthroughs/`](walkthroughs/index.md).
