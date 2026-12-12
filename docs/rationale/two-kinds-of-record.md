# Why there are two kinds of record, and why they differ

<!-- summary: Why there are two kinds of record, decision records and capability specs, and how they differ. -->

## Context

A project's durable knowledge mixes two things that age differently and are read for different
reasons: choices about how the system is built, and the behaviour its users see. Put together, they
blur — a document about rate limiting ends up holding both the 429 a client receives and the reason the
limit sits at the gateway. A store also has to stay worth reading: a tool that pushes one record per
change produces a store nobody reads.

## Decision

There are two kinds of record, orthogonal to each other, separated by one question: **would someone who
only *uses* the product notice?**

- **No** → a **decision record**: what was chosen and why — the trade-off and the rejected alternative.
- **Yes** → a **capability spec**: what the system does — the flow, its branches, its edge cases.

Both often cover the same topic without overlapping. The spec fixes the limit facing the actor (*"past
N req/min you get a 429"*); the decision fixes the mechanism and why that one (*"rate limiting is applied
at the gateway, not in each handler"*).

### What a decision is

A decision picks one option over others, has a why, and endures as a constraint on the code that comes
next. A trade-off, a convention and a policy all qualify, and the format does not tag which is which.
A unit of work, an acceptance criterion, a TODO, incidental code, implementation detail and observable
behaviour are not decisions. Nor is a guessed why: a record whose rationale was reconstructed to fill the
section is worse than no record, because it will be trusted. Where the why is not known, the record says
so.

A decision's body is four sections: context, decision, alternatives, consequences. The alternatives are
what separate a decision from a rule someone wrote down — with no rejected alternative, there was no
choice.

### What a capability spec is

A spec describes behaviour, not construction; every rule in it is checkable as a concrete Given / When /
Then; and it states what the capability does today, not what one change did to it. It is edited in place,
never written as a delta.

### Why their layouts differ

- **A decision is closed by component.** It never spans components: if two surfaces reach the same
  conclusion, those are two records, because the context that justifies each is different. This is what
  lets one component's decisions be read on their own.
- **A capability crosses components.** A signup that starts in the UI, passes through the API and can be
  triggered from the CLI is one capability, not three.

The general rule: **a single-valued axis becomes a folder; a multi-valued axis becomes a property.** The
component is a decision's folder and a spec's frontmatter list.

Every level of the store declares when to descend into it, in an index that holds only a title and a
description and never lists its contents. Listings are generated from frontmatter, the way a host builds
a list of available skills, so there is nothing to fall out of sync. That is why a record's description
states the decision itself, not the area it covers: it is what an agent reads to decide whether to open
the file.

### What is deliberately left out

- **Two statuses only, `accepted` and `pending`.** There is no approval queue, no `proposed`, no
  `rejected` (a rejected option is an alternative inside the record that rejected it), and no
  `superseded` or `deprecated` — a record is edited in place and git carries the history.
- **No `date`.** Git knows when a file was created and changed and cannot drift; a hand-written date lies
  the moment someone edits without updating it.
- **No generic "related" link and no `supersedes`.** A bare "related" link carries no test for when it
  applies, so it gets used for everything and stops meaning anything. Where one record bears on another
  in a way that is not "serves" or "depends on", the prose says so.
- **No volatile identifiers in the prose.** A record that names a class, a method, a column or a file
  path dies at the next rename while still reading as true. Names an external consumer would also use — a
  technology, a public endpoint, an exposed error code — survive.
- **No scope globs and no list of verifiable assertions in a decision.** The component already ties a
  decision to a surface, and a glob rots silently when a folder moves. A list of checkable assertions
  would make drift measurable, but someone would have to run those checks, and that is not the format's
  job.
- **No diagram stored in a spec.** A diagram is rendered from the prose on demand, so it is always a view
  and never a second source that can drift. Flowcharts are used rather than sequence diagrams, because a
  sequence diagram would force each step to name internal components.

### A deliberate absence is a decision

"We looked at this and there is nothing to decide" is a normal accepted record. A generated listing only
shows what exists, so without one a reader cannot tell "nobody looked" from "someone looked and it does
not apply" — and those call for opposite behaviour.

## Alternatives considered

- **One kind of record for everything.** Rejected: behaviour and choices age differently, and mixing them
  blurs both.
- **Decisions that span components.** Rejected: each component has its own context and its own way of
  doing things.
- **One spec per component.** Rejected: it would split one capability into several documents that drift
  apart.
- **Hand-written index files that list records.** Rejected: they fall out of sync; listings are generated.

## Consequences

- Writers have to apply the boundary test, and some topics need one record of each kind.
- `validate` can check structure — frontmatter, statuses, sections, a branch anchored to a step that
  exists — and never whether a decision still holds. That is reading, not linting.
- A record without a known why has to say so instead of looking complete.
- Opening a spec in a markdown viewer shows no diagram; the diagram is a command away.

## Related

- [a-framework-that-never-decides.md](a-framework-that-never-decides.md)
- [annotations-are-comments.md](annotations-are-comments.md)
- [Write a record](../flows/write-a-record.md)
- [Decision record format](../reference/record-decision.md)
- [Capability spec format](../reference/record-spec.md)
- [Store layout](../reference/store-layout.md)
