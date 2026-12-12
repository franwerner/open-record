# Why the catalogues are data inside the binary, queried by command

<!-- summary: Why the concerns and verification catalogues are data embedded in the binary and queried by command. -->

## Context

openrecord ships two catalogues, both guides for whoever writes records. The **concerns catalogue** says
what a project usually has to decide: ten concerns (the folder vocabulary a decision is filed under) and,
under each, the topics where a decision is often worth recording. The **verification catalogue** says,
for every kind of record, what it has to contain to be verifiable, with what kind of mechanism, when that
check runs and how far a tool gets on its own. Skills and agents need both in every project, and both
must match the binary that reads the store.

## Decision

Both catalogues are **structured data embedded in the binary** — `internal/catalogue/concerns.json` and
`internal/verification/verification.json`, each embedded by the only package that reads it — and they
**never enter a project**. The store only ever holds concerns that actually have a record in them.

They are reached only through commands that answer **one level at a time**: the list of concerns, one
concern with its boundaries and topics, one topic; the verification vocabulary and keys, one gate, one
entry. An agent goes down only as far as its step needs, so it never loads a whole catalogue to read one
entry.

What the catalogues do not hold lives where it is used. How an agent should use them — that topics are a
discovery checklist and never folders, that a claim must be written so a check could fail, that a
partial check is never reported as passed — is in the shared files the skills read
(`deploy/_shared/concerns.md`, `deploy/_shared/verification.md`). The reasons are here.

The topics name nothing: they exist so an agent facing an empty component knows what to ask, and
subgroups are not taken from them. A project that needs a concern the catalogue lacks invents it. The
verification catalogue names tools only as examples, never as a choice: picking one is a decision a
person makes about a real project.

## Alternatives considered

- **One Markdown document per catalogue, printed verbatim or sliced by heading.** This was the previous
  design: the document was the deliverable, and printing it unchanged meant nothing could drift from what
  shipped. Rejected because the documents grew to hundreds of lines mixing data, vocabulary, instructions
  and history; the code parsed them with patterns that a formatting change could break silently; and
  `concerns` could only hand an agent the whole document. Structured data keeps one source of truth
  without those costs, and a schema test now guards what the formatting conventions used to.
- **Copying the catalogues into each project.** Rejected: the store only ever holds concerns that have a
  record in them.
- **Referencing the catalogue by file path from a skill.** Rejected: the data is not where the reader is.
  The shared guidance files are deployed next to the skills; the data stays behind the command.

## Consequences

- Reading a catalogue needs the binary, and a catalogue changes only with a new openrecord release.
- A test checks both files against their schema and against each other: every decision key in the
  verification catalogue is a `<concern>/<topic>` that exists in the concerns catalogue.
- A project's own concerns outside the catalogue have nothing to copy from and are written from scratch.

## History

- **The `quality` concern was dissolved.** The catalogue used to ship an eleventh concern, `quality`. The
  name collided with the `quality` *spec* type — one vocabulary cannot carry the same word for two
  meanings, the same reason `data-lifecycle` is not called `lifecycle`. Its topics did not share one
  fate: `nfr-performance` was retired, because the objective is now a `quality` spec and the mechanism is
  asked about elsewhere (`runtime/caching`, `data/data-access`, `runtime/concurrency-async`,
  `delivery/deployment-topology`); `scalability` moved to `runtime/scaling`; `i18n-l10n` moved to
  `domain-logic/i18n-l10n`, broadened to formats, time zones and currencies. Records a project already
  filed under its own `quality` folder keep working: a project's concern never depends on the catalogue.
- **The landing values are the old stages renamed.** `edit` became `on-change`; `pr` and `main` both
  became `pre-merge`, because both are a whole-project gate before code is on the trunk; `release` and
  `scheduled` both became `pre-release`, because both measure against something that is not yet, or not
  only, production; `production` kept its name; `human` became `manual`.

## Related

- [two-kinds-of-record.md](two-kinds-of-record.md)
- [checks-and-sandbox-registries.md](checks-and-sandbox-registries.md)
- [Write a record](../flows/write-a-record.md)
- [`concerns`](../reference/cli-store.md#concerns), [`verification`](../reference/cli-store.md#verification)
