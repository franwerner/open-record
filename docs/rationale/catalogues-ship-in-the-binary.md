# Why the catalogues ship inside the binary

## Context

openrecord ships two catalogues. The concerns catalogue is the folder vocabulary a decision is filed
under, with the topics projects usually have a decision about. The verification catalogue says, for every
kind of record, what it has to contain to be verifiable and how. Skills and agents need both, in every
project, and both must match the binary that reads the store.

## Decision

Both catalogues live inside the binary and **never enter a project**. They create nothing: the store only
ever holds concerns that actually have a record in them. A command prints each one, and that is the only
way to reach them. A skill or instruction that named a file path would be pointing at something that does
not exist where it is read; everything a consumer needs comes through a command.

Each document is printed **verbatim** from the embedded copy, whole or as one entry sliced out of it,
never rebuilt from parsed entries: the document is the deliverable, and anything that reassembled it would
drift from what ships. A machine-readable listing of the concern names exists for a caller that wants to
pick one rather than read; the topics stay out of it, because they name nothing and exist to be read.

The topics are a discovery checklist, not names: they are there so an agent facing an empty component
knows what to ask, rather than staring at a blank folder. Subgroups are not taken from them. A project that
needs a concern the catalogue does not have invents it. The verification catalogue names tools only as
examples, never as a choice.

## Alternatives considered

- **Copying the catalogues into each project.** Rejected: the store only ever holds concerns that have a
  record in them.
- **Referencing the catalogue by file path.** Rejected: the path does not exist where the reader is.
- **Rebuilding the printed document from parsed entries.** Rejected: it would drift from what ships.

## Consequences

- Reading a catalogue needs the binary.
- A catalogue changes only with a new openrecord release.
- A project's own concerns outside the catalogue have nothing to copy from and are written from scratch.

## Related

- [two-kinds-of-record.md](two-kinds-of-record.md)
- [checks-and-sandbox-registries.md](checks-and-sandbox-registries.md)
- [Write a record](../flows/write-a-record.md)
- [`concerns`](../reference/cli-store.md#concerns), [`verification`](../reference/cli-store.md#verification)
