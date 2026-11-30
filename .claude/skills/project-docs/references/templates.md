# Templates — flows, rationale, reference

Three document types, never mixed in one file. Ask one question to place a fact:

| The fact answers | Type | Folder |
| --- | --- | --- |
| What happens, in which order, from the user's or agent's side? | Flow | `docs/flows/` |
| Why is it this way and not another? | Rationale | `docs/rationale/` |
| What exactly is it: command, flag, output, code, format, path? | Reference | `docs/reference/` |

A flow that needs a flag links to reference; a reference that needs a reason links to rationale; neither
copies the other.

## Flow — `docs/flows/<journey>.md`

Functional only: no flags, JSON shapes, file formats, finding-code tables or internals. Command names
may name a step and link to their reference section.

~~~~markdown
# <Journey, as an action: "Implement under a run">

<One paragraph: what this flow is for and when you are in it.>

## Flow

```mermaid
flowchart TD
  A[run start] --> B[run tasks set]
  B --> C[run task start]
  C --> D{checks pass?}
  D -- yes --> E[run task done]
  D -- no --> C
```

## Steps

1. **<Step name>** (`<command>`, see [reference](../reference/<file>.md#<command-slug>)) — what the person
   or agent does, and what openrecord does in response.
2. ...

## Related

- Hands off to: [<other flow>](<other-flow>.md)
- Why: [<question>](../rationale/<file>.md)
- Exact syntax: [<file>](../reference/<file>.md)
~~~~

One Mermaid diagram per lifecycle; labels use real command names, hooks and states.

## Rationale — `docs/rationale/<question>.md`

The reasoning only. Never invent a reason the code or history does not support.

~~~~markdown
# <The question, as a title: "Why compliance is computed, never stored">

## Context
<The problem or force that made a choice necessary.>

## Decision
<What was chosen, in one or two paragraphs.>

## Alternatives considered
- **<Alternative>** — why it was rejected.

## Consequences
<What it costs, what it rules out, what it makes easy.>

## Related
- [<flow>](../flows/<file>.md), [<reference>](../reference/<file>.md#<slug>)
~~~~

## Reference — `docs/reference/<area>.md`

Facts only, verified against the code. Every command section has an explicit anchor equal to the full
command with dashes.

~~~~markdown
## `run task done` {#run-task-done}

<One sentence: what it does.>

```
openrecord run task done <task-id> [--flag <value>]
```

| Flag | Meaning |
| --- | --- |
| `--flag` | ... |

Output: <JSON shape or example>. Exit codes: <list>. Findings: <codes>.

Why: [<question>](../rationale/<file>.md).
~~~~

New commands are also added to the command table in `docs/reference/README.md`.
