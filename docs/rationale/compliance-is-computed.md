# Why compliance is a history of events with a computed state

<!-- summary: Why compliance is a history of events per record with a computed state, never the source of truth. -->

## Context

Nothing in the store remembers whether the code a record governs was ever checked against it, or whether
it still holds. Without that, any automation implementing records would have to reverify the whole store
on every run, which stops scaling once a project has more than a handful of accepted records.

## Decision

A compliance registry keeps, per record, the history of times the code was compared against it.

**A shortcut, never the source of truth.** The truth is always comparing the real code against the real
record; compliance only remembers the last time that comparison was made, against which exact version of
the record, and what it found. A record with no history is **unknown**, not unimplemented: the first thing
any flow working through it does is find out. A project adopting openrecord starts with every record
unknown, and that is the normal state, not a backlog of failures.

**One file per record, mirroring the store's layout**, so two records never contend for the same file. It
is committed together with the code that earned the event: if a change never reaches the main branch, its
compliance never claims anything either.

**Events, kept whole.** The history is an array of events rather than the last one, so it reads without
digging through git. Each event carries the record's body hash at that moment and a date, both filled by
the binary. Fulfilling events must say what verified them; a blocking event must say, in a structured
list, what blocks it — a pending record, a contradicting one, or a decision nobody has written yet —
instead of a free-text reason.

**No reason, author or commit fields.** A commit cannot record its own hash, and git already answers
"which commit" whenever that matters; storing it a second time could only drift.

**The state is computed, never stored.** It is recomputed from the history and the record's current body
hash, so it cannot go stale on its own the way a cached field could. An edit to the record makes a
fulfilled event outdated; a blocking event stops counting once the record changes.

**`possibly_stale` is a flag, never a verdict.** It means the code governing a record changed since the
last look, and the record did not. It is based on git, never on dates: clocks differ between machines, and
a rebase rewrites commit dates without changing content. Its reference point is the last commit that
touched the record's compliance file. It counts only files whose most specific component is the record's
own, deliberately narrower than finding what governs a file: with a root component declared over the whole
repository, every change anywhere would otherwise mark every root record and the warning would stop
meaning anything. What that gives up — a root rule quietly violated from within a narrower component — is
what root's own checks catch instead. Outside a git repository the flag is always empty rather than
refusing the whole report.

**Only a run writes events.** There is no command to log an event by hand: an event is something the
binary records when the work behind it happened, never something a caller asserts. Implementing records,
writing records about code that already exists, and re-checking a record are the same flow — a run whose
task covers the record, runs its checks, and closes. Every event is written in the run's worktree and
reaches a branch only when the run's branch is merged.

## Alternatives considered

- **Reverify everything on every run.** Rejected: it does not scale.
- **A stored state field.** Rejected: a cached state can go stale; a computed one cannot.
- **A commit field, author field or free-text reason.** Rejected: a commit cannot name itself, git already
  knows, and a free-text reason is replaced by a structured list of blockers.
- **Date-based staleness.** Rejected: clocks differ, and rebases rewrite dates.
- **Marking every component that contains a changed file.** Rejected for staleness: it would mark every
  root record on every change.
- **Logging events by hand.** Rejected: a caller could assert work that never happened.

## Consequences

- Most records in a healthy project are up to date and are reported as a count, not a list.
- A run that closed a record with nothing verifying it says so explicitly rather than pretending
  verification happened.
- Re-checking a record that still holds requires a run, not a one-line command.
- A tampered compliance file blocks appending new events until it is restored.

## Related

- [runs.md](runs.md)
- [integrity-hashes.md](integrity-hashes.md)
- [annotations-are-comments.md](annotations-are-comments.md)
- [Check a record is still true](../flows/check-a-record-is-still-true.md)
- [Implement under a run](../flows/implement-under-a-run.md)
- [`compliance status`](../reference/cli-verify.md#compliance-status),
  [`run task done`](../reference/cli-run.md#run-task-done)
- [Store layout](../reference/store-layout.md)
