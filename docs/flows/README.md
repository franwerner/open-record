# Flows

<!-- summary: Index of the flows: what a person or an agent does with openrecord, step by step. -->

What a person or an agent does with openrecord, step by step, and what openrecord does in response.
These pages describe the work, not the syntax: every exact command, option and output lives in
[`../reference/`](../reference/README.md), and the reasons behind each design choice live in
[`../rationale/`](../rationale/).

Read them in this order the first time:

1. [Set up a project](set-up-a-project.md) — install openrecord, declare what the project is made of,
   and hand the agent its skills and its guard.
2. [Write a record](write-a-record.md) — put a decision or a capability into the store; nothing
   malformed ever lands.
3. [Find what governs a change](find-what-governs-a-change.md) — before touching code, find the records
   that constrain it.
4. [Answer a question from the records](answer-a-question.md) — what the project already decided, with
   the records' paths, when there is no code to change.
5. [Implement under a run](implement-under-a-run.md) — every code change goes through a run: a plan,
   tasks done in series in a worktree of their own, checks, and a recorded result.
6. [Guard a session](guard-a-session.md) — what stops an agent from editing the store by hand or
   changing code outside a task.
7. [Check a record is still true](check-a-record-is-still-true.md) — well-formed is not the same as
   true; how a record is held against the code and against the other records.
