# Why answering a question is a skill of its own

<!-- summary: Why answering a question is its own skill, separate from consulting before a change. -->

`openrecord-consult` used to cover two jobs: finding what governs code before it changes, and answering
questions about what was decided. They share a tool, `search`, and little else.

## The problem

Consulting before a change starts from the files about to change (`impact --files`), and every search it
runs has to be worked through: each served record marked `governs`, `contradicts` or `unrelated`, and
the work held until `review status` passes, because later code builds on those verdicts. A question
has no files and no later work. Sent through the same walk, an agent has nothing to start step 1 from,
and a search costs it a mark per served record before it may go on.

That is what happened when it was measured. In 30 real Claude Code sessions over the 524-record
MediCore fixture (`tools/sessionbench`, `evals/fixtures/medicore/benchmarks/search/`), every agent loaded the consult
skill for questions phrased as tasks with no code to touch, and 27 of them never ran `search`: they
listed and grepped `.openrecord/` instead. They found the target every time, at about 28 seconds and
US$0.53 a session at API prices, naming 7.5 records of which 3.8 were not expected. The three that did
search rewrote the vague question into its subject themselves before calling it.

## The choice

- **`openrecord-ask`** answers questions: one or two searches over the specs and the components the
  question concerns, a judgment from each served record's part, the answering records read whole, a
  descent with `map` when search does not settle it, and an answer with the records' paths and status.
  It marks only the records it reads, `governs`, because the mark is what lets it read them; the answer
  is the verdict.
- **`openrecord-consult`** is only for changes. Its search step is no longer a complement to `impact`:
  it always runs, because `impact` reaches only what is filed under the components that contain the
  files, and when there are no files yet it is where the walk starts. Its marks and its stop on a
  contradiction are unchanged.
- **How to call `search` and read its output is written once**, in `deploy/_shared/search.md`, read by
  both skills before they search, so the two cannot drift apart; what goes in `--context` and what
  happens after stays in each skill.
- **Asking for a change** ("I want workers") is neither: it is a new record, `openrecord-capture`, with
  its draft checked by `openrecord-reconcile`.

## Rejected

- **An LLM step inside `search` that rewrites the query.** The caller is already a model with the task
  in front of it, and the sessions that searched rewrote the question themselves. The skills ask for
  that rewrite in `--question` (then `--semantic`) instead of paying a second model for it on every search; an earlier
  measurement of a DeepSeek step in search added about 2.5 s and US$0.003 a search for no gain.
- **Making `search` mandatory through a command that refuses to go on without one.** It would add
  friction to every change; the consult skill states it as a rule first, and a later measurement with
  code in the fixture says whether that is enough.

## What it costs

Two skills whose descriptions must not overlap: a question that is really a change has to land in
consult or capture, not in ask. The descriptions name each other's cases for that reason.
