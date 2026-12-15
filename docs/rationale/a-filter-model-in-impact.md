# Why `impact --for-review` asks a filter model, and why it only discards

<!-- summary: Why designing a task hands the worker its files' whole scope minus what a filter model finds clearly unrelated, with no top-N, and why the model never selects what governs. -->

## Context

Designing a run task starts from `impact --files`: every decision of every component containing the
task's files, `root` included, and the specs naming them. Two ways of handing that scope to the agent
both failed when measured on `shop` with 12 generic development rules added (error wrapping, test
naming, named constants…), each labelled as governing all 20 labelled tasks (`tools/impactbench`,
2026-12-15; the review stood in by the labels):

- **Ranked against the task**, as `search` ranks, the scope kept 21% of the generic rules. Their titles
  resemble no task, so embeddings and Jev score them low and the top 10 semantic hits leave them out.
  Adding questions about the code being written lifted it to 52%, only for the rules a question named.
- **Unranked**, the scope kept 100% of every rule that governs, but it is every record of the
  components: about 59 per task on `shop`, and it grows with each component, not with the task.

## Decision

`impact --files --for-review --context TEXT` hands the worker the whole scope minus what a filter
model finds **clearly unrelated** to the task, with no count limit. The filter model
(`anthropic/claude-haiku-5.5`, reasoning on, through OpenRouter) reads the task and each record's path,
title and description, at most 300 records per request, and names only what to discard; when unsure it
keeps. The worker then reviews what is left with `review mark`, as for a search, and only what it marks
`governs` or `contradicts` is granted. openrecord still never decides what governs a change: the model
only removes what cannot, and the review decides.

On `shop` it kept 35 of 59 records per task with 100% of the records that govern and 94% of the
secondary ones, for about US$0.0013 and 9 s per task. DeepSeek v4.1 flash, half the price per token,
kept 98% and, reasoning longer, cost about four times as much and took 35 s. Without reasoning, both
models lost between 9% and 40% of the rules.

## Alternatives considered

- **Rank and cut, as `search` does.** Rejected: the cut drops the rules that resemble no task, and no
  threshold keeps them without keeping almost everything (`Jev >= 0.1` kept 98% and removed 20%).
- **Hand over the whole scope.** Rejected: it grows with the components, every task reviews all of it,
  and a long list is reviewed worse.
- **Let the model select what governs, with no review.** Rejected: measured, it kept 14 records and lost
  47% of the generic rules and 9% of the specific ones, to save about 3,000 tokens per task. Asking what
  is clearly unrelated has an easy answer; asking what governs needs the whole task.
- **A subagent that reviews and hands back only what governs.** Rejected by the person: a handoff loses
  what the worker needs to apply, and the one that designs is the one that must review.
- **Marking rules as applying always, or to file patterns.** Rejected by the person: a pattern couples a
  record to file names that do not say what code it governs, and a rule that applies to everything is
  still a rule the review can judge.
- **Following declared relations (`depends-on`, `serves`) from what governs.** Measured: it added
  nothing the scope did not already hold.

## Consequences

- `--for-review` needs the network and `OPENROUTER_API_KEY`, as `search` does, and fails with
  `filter-unavailable` rather than hand over an unfiltered list.
- A judgement-making model now runs inside openrecord, bounded to discarding: it never marks, grants
  or selects.
- Its cost grows with the scope, about 70 input tokens per record; what it keeps grows far less. With the
  fixtures split by real boundaries (2026-12-15, [why](components-follow-directories.md)):

  | Fixture | Scope per task | Kept per task | Governing rules in scope | Kept |
  | --- | --- | --- | --- | --- |
  | `shop`, by feature | 47 | 23 | 88 | 87 |
  | `shop`, one component | 199 | 31 | 101 | 99 |
  | `medicore`, by feature | 99 | 20 | 73 | 72 |
  | `medicore`, real boundaries | 469 | 35 | 95 | 94 |

  Scopes of thousands of records are not measured yet.
- The worker's own review is what decides, and it is better than a second model call. On 12 of those tasks
  with real boundaries (2026-12-15), real Claude Code sessions (Sonnet) designing the task marked 81 of the
  85 governing rules they were handed. Given the same lists and questions in one API call, with reasoning,
  Haiku marked 68 and 67 in two runs and Sonnet 67, and none found a rule the session had missed. The
  session also marks more: 294 of 480 records against about 155, so it reads more than it needs.
- A rule filed under a component that owns none of the files is out of its reach; only `search` finds it.

## Related

- [find-what-governs-a-change](../flows/find-what-governs-a-change.md),
  [implement-under-a-run](../flows/implement-under-a-run.md)
- [cli-find.md#impact-for-review](../reference/cli-find.md#impact-for-review)
- [a-framework-that-never-decides](a-framework-that-never-decides.md),
  [search-needs-embeddings-and-jev](search-needs-embeddings-and-jev.md)
