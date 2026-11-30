# Why `search` requires qmd and Jev, with no degraded mode

## Context

Finding the records that bear on a piece of work takes two kinds of match: literal (the words appear) and
by meaning (the record is about the same thing in other words). The literal half is deterministic and
belongs to the binary. The meaning half needs a model. Records are many, and an agent needs a short,
ranked set it can actually read.

## Decision

**Two models run at query time, and only at query time**, both inside `search`:

- **qmd**, a separate project in its own repository, is executed as a subprocess for the meaning-based
  pass. Semantic search is not openrecord's own; the binary merges what qmd returns with its own literal
  pass.
- **Jev**, a ranking model reached over OpenRouter, scores every scoped record from its title, description
  and the context the caller gives. Record bodies are never sent.

**Neither model decides which records govern a piece of work.** The embedding model is the meaning-based
pass, and Jev's score is a ranking input to what gets served, never a verdict. The served set is a union —
the top few by score, everything above a threshold, every literal hit and every semantic hit — so a record
a pass actually hit is never dropped on ranking alone. Everything else is listed as discarded, never gone.
No query-expansion or rerank model runs on top of either. A tool that decided which records govern a piece
of work would need a judgement-making model of its own, and would stop being a tool about a format.

**Both are required.** `search` fails outright without a usable qmd with embeddings, and without the
OpenRouter key. There is no degraded mode and no partial result; each failure names its fix.

**Every search is stored**, git-ignored and invisible to every other command, so a person can review what
was served and what was discarded.

**qmd is pinned to one release**, not the latest. Following the latest release would need a stable
contract that is not on offer: every release would reach every machine without anyone reading it first,
and openrecord depends on qmd's status, version and collection commands keeping their shape. The pin is
also what qmd's status report compares against. Each project keeps its own qmd index, never the global
one, and model choices and credentials go in the project's git-ignored environment file, never in a
committed one.

## Alternatives considered

- **A degraded mode without qmd or Jev.** Rejected: there is no partial result.
- **A model that decides what governs a change.** Rejected: see
  [a-framework-that-never-decides.md](a-framework-that-never-decides.md).
- **Query expansion or a rerank model on top.** Rejected for the same reason.
- **Following qmd's latest release.** Rejected: no stable contract, and nothing to compare against.

## Consequences

- `search` needs a network key and an installed, indexed qmd before it works at all.
- No score ever appears in the output; ranking only orders what is served.
- Updating qmd means updating openrecord's pin.
- Every other command stays deterministic and works offline.

## Related

- [a-framework-that-never-decides.md](a-framework-that-never-decides.md)
- [Find what governs a change](../flows/find-what-governs-a-change.md)
- [Set up a project](../flows/set-up-a-project.md)
- [`search`](../reference/cli-find.md#search), [`qmd install`](../reference/cli-find.md#qmd-install),
  [`jev status`](../reference/cli-find.md#jev-status)
