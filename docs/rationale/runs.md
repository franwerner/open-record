# Why implementation goes through runs

<!-- summary: Why implementation goes through runs: a run is a unit of work, not a session. -->

## Context

Implementing records is long work: computing what to do, splitting it into tasks, writing code, checking
it, and stopping when a question only a person can answer comes up. A session can end at any point, and
one session may start several pieces of work. Meanwhile the records and checks the work is judged by must
not move under it.

## Decision

**A run is a unit of work, not a session**: one scope, one plan, one set of tasks, eventually one pull
request. It can span several sessions, which is the point of writing it down — a long implementation can
be cut short and picked up later without redoing what is done. A run is never a record: it does not
describe the system, it is the work of one pass over it.

**Every run works in its own git worktree, on its own branch**, so two runs, or a run and the person,
never edit the same files. Starting a run carries the store as it stands, uncommitted records included,
because they are what the run implements; uncommitted code stays where it is, as the person's work in
progress. A failed start leaves nothing behind.

**Runs are local state.** They live in the git-ignored part of the store, in the main checkout, so a run
exists once whichever checkout a command runs from (see
[finding-and-splitting-the-store.md](finding-and-splitting-the-store.md)). Their files carry the store's
integrity hash, and a command refuses to work from one that no longer matches. `validate` does not walk
them: they are never records.

**A task's definition and its execution are separate files.** Replanning touches only the definitions; a
task starting, finishing or being blocked touches only that task's own execution file. The two things a
replan has to decide — what a task covers, and what is already done — never contend for the same write.

**Writes to the store are refused during a task.** While any run has a task in progress, the commands that
write a record or a check's configuration refuse in the repository that task works in. A task implements
what the records already say and is judged by the checks already declared, so it must change neither: a
decision the task needs and nobody made becomes a **gap** — a question only a person can answer, with the
evidence that raised it — never a record the agent writes for itself, and a failing check is fixed in the
code, never loosened. In the main checkout or another run's worktree the commands work as usual, which is
how a person resolves a run's gaps while it keeps working. The refusal lives in the binary, so it holds
whether or not any agent hook is installed, and an artifact that cannot be read or trusted makes it refuse
too: a guard that cannot tell refuses.

**A task is designed from more than its own records.** The plan says what a run must implement; the
code it writes must also keep every other rule that applies to it. `impact --files` alone was not enough:
on the `shop` fixture it returns, for any file of a component, every record of that component (32 for a
payments file) and nothing filed under another one, so a platform rule such as routing external calls
through the outbox never reached a payments task, while fraud screening did. The design therefore also
runs one `search` for the task over the whole store, which finds a rule wherever it is filed, and asks
`impact --files` to rank its own records against the task, which keeps the component's rules from
competing with the whole store; the design names the record behind each choice. Which of `impact`'s
records apply is decided by the same pipeline as a search and stored as one, never by the agent reading
descriptions: a choice made by the agent leaves nothing to review or measure, a stored ranking does.

**No retention yet.** Nothing under runs is deleted automatically; that will be decided once there is more
experience to decide from.

## Alternatives considered

- **Tie work to a session.** Rejected: an interrupted session would lose its progress, and one session may
  hold several pieces of work.
- **Work in the current checkout.** Rejected: two runs, or a run and the person, would edit the same files.
- **Let an agent write the record it is missing.** Rejected: the work would define its own target; a
  missing decision is a gap for a person.
- **Let an agent loosen a failing check.** Rejected for the same reason: the check is the judge.
- **Rely on a hook for the write refusal.** Rejected: a refusal in the binary holds without any harness.
- **Design from `impact --files` alone.** Rejected: it is per component, so it misses every rule filed
  elsewhere and hands over the whole component, relevant or not.
- **Let the agent pick `impact`'s records by their description.** Rejected: nothing records what it left
  out, so how often it is right cannot be measured.
- **Rank the component with `search --for decisions/<component>` instead.** Rejected: `--for` cannot
  name the specs that name a component, and the agent would have to turn files into components itself.

## Consequences

- The person's own checkout stays free to edit records while a run works elsewhere.
- Work blocked on a missing decision stops and waits for a person instead of guessing.
- Old runs accumulate until retention is decided.

## Related

- [compliance-is-computed.md](compliance-is-computed.md)
- [the-guard-blocks-agents.md](the-guard-blocks-agents.md)
- [Implement under a run](../flows/implement-under-a-run.md)
- [`run start`](../reference/cli-run.md#run-start), [`run task done`](../reference/cli-run.md#run-task-done)
- [Store layout](../reference/store-layout.md)
