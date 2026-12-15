# Why `impact --for-review` opens a session of its own to review the records

<!-- summary: Why designing a task gets its records from a Claude Code session that starts from nothing and only reviews them, in three steps and with no top-N, instead of the agent reviewing them itself. -->

## Context

Designing a task starts from `impact --files`: every decision of every component containing the task's
files, `root` included, and the specs naming them. With components that follow real boundaries that is the
whole application: 199 records on `shop`, about 470 on `medicore`, of which some ten govern a given task.
Something has to find those ten, and two earlier ways were measured and replaced:

- **Rank and cut, as `search` does.** It kept 21% of the general rules (error wrapping, test naming): they
  resemble no task, so they score low.
- **A model over OpenRouter that only discarded, then the agent's own review.** It worked — 96.5% of the records a task
  needed — but the agent spent about 11,000 tokens of its context per task on judging records it would
  mostly not use, more than on reading the ones it kept and designing (about 7,200). It also needed a key.

## Decision

`impact --files --for-review --context TEXT` opens **one Claude Code session that knows nothing but the
task and the records**, and asks it three things in turn:

1. from the path, title and description of every record, which are clearly unrelated to the change;
2. of the rest, from the same lines, what each would change in the code: it *governs* the change, it is
   only *related* to it, or neither;
3. the same question again, now with the full text of the records the second step left.

What survives is handed over with its group and a one-line note. The review is stored, and the records are
granted to the session that ran the command, which reads the originals. The agent marks nothing.

- **The binary opens the session, not the agent.** The review cannot be skipped, and the list never passes
  through the agent's context.
- **The session starts from nothing**: no tools, MCP servers, settings, hooks, memory files or history. Run
  without turning settings off, it read the user's `CLAUDE.md` and their hooks' output.
- **An answer is checked before it is used**: every record judged exactly once, with a known group and a
  note. One retry, then the command fails. Nothing is ever handed over unreviewed.

Measured on 6 labelled tasks that were not used to choose the design, two runs each, 351 records judged
blind by another model (2026-12-15):

| Reviewer | Governing records found | Handed over per task | Useful | Seconds |
| --- | --- | --- | --- | --- |
| **One session, three steps** | **94 of 94** | 31 | 74-87% | 52 |
| Three sessions, the first with Haiku | 91 of 94 | 22 | 85-93% | 63 |
| Haiku discards, one session reads the rest in full | 91 of 94 | 23 | 84-92% | 51 |

Counts leave out 12 general rules added to `shop`, of which the single session found 70 of 72.

## Alternatives considered

- **One request that does everything.** Rejected: given the whole scope and asked what governs, models
  found 87% to 94% of the records needed.
- **Let the agent review.** Rejected for the context it costs. The reason for it had been that a handoff
  loses what the worker needs; here nothing is summarised, the worker reads the records themselves. Its
  review did not get worse as its session grew: 95% on the first three tasks of a session, 98% on the next
  three.
- **A subagent launched by the agent.** Rejected: the agent could skip it, and either the agent or the
  subagent would need a tool to get the records.
- **Hand over only the *governs* group.** Rejected: it held 85 of the 94. Both groups are handed over,
  labelled.
- **Three sessions, or Haiku for the first step.** Cheaper by about a third, with fewer records to read.
  Rejected because they lost rules: a rule that is missing breaks something nobody notices, and a record
  too many only costs reading it.
- **Ask the agent for a list of what the change touches, or give the reviewer a fixed question per concern.**
  Measured against a paragraph describing the task, on the same 6 tasks twice: all three found 94 of 94 and
  handed over 29 or 30 records. Rejected as one more thing to write, or to send, for nothing.
- **A model over an API key.** Found the same; rejected as the only way, so designing a task needs no key.

## Consequences

- Designing a task needs Claude Code installed and logged in, and uses that login's allowance: about 44,000
  new tokens read, 82,000 from the cache and 6,000 written per task. It takes about a minute, up to 97
  seconds measured, close to the two minutes an agent's shell command gets by default.
- The binary runs an agent session, though one that cannot act
  ([a-framework-that-never-decides](a-framework-that-never-decides.md)).
- The task the session judges against is what the agent wrote in `--context`. The binary checks that it
  is there, not that it is right; it is stored with the review.
- About one record in five handed over is not needed. Scopes of thousands of records are not measured.
- A rule filed under a component that owns none of the files is out of its reach; only `search` finds it.

## Related

- [cli-find.md#impact-for-review](../reference/cli-find.md#impact-for-review)
- [Implement under a run](../flows/implement-under-a-run.md)
- [Why a component follows a real boundary](components-follow-directories.md)
