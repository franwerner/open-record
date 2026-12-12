# Write a record

<!-- summary: Writing a decision record or a capability spec so it outlives the conversation it was settled in. -->

You are in this flow when something deserves to outlive the conversation it was settled in: a choice
and its reason (a decision record), or what the system does as seen by whoever uses it (a capability
spec). Usually a person and the `openrecord-capture` skill reach it at the end of a piece of work, or
the onboarding and mining skills reach it while filling a store. openrecord does not write the prose —
the *why* is not something a binary can produce — but it checks every record on the way in, so a
malformed record can never exist in the store.

## Flow

```mermaid
flowchart TD
    Q{"Would someone who only uses the product notice?"} --> |"No"| DEC["A decision: what was chosen and why"]
    Q --> |"Yes"| SPEC["A capability spec: what the system does"]
    DEC --> WHERE["Find its place: component, concern, maybe a subgroup"]
    SPEC --> TYPE["Pick its type: flow, rule, lifecycle, process or quality"]
    TYPE --> WHERE
    WHERE --> LVL{"Does that level exist yet?"}
    LVL --> |"No"| LA["level add: create it with when-to-descend prose"]
    LVL --> |"Yes"| RW
    LA --> RW["record write: frontmatter and whole body"]
    RW --> V{"Validated on the way in"}
    V --> |"Any finding is an error"| R["Refused: nothing written, the same findings validate reports"]
    R --> RW
    V --> |"Holds"| OK["Written, its integrity hash stamped"]
    OK --> INFO["Reply: a spec's anchors and the decisions serving it; a decision's dependents"]
    INFO --> REC["openrecord-reconcile: check it against what it could contradict"]
    OK --> LATER["Later: record edit replaces one section by its heading"]
```

### 1. Decide which kind of record it is

One question draws the line: **would someone who only uses the product notice?** If not, it is a
decision — the mechanism and why that one, with the alternative it beat. If so, it is a capability
spec — the flow, the limit, the states an actor observes. The two often cover the same topic without
overlapping: the spec fixes "past N requests a minute you are refused", the decision fixes "the limit
is applied at the gateway, not in each handler".

A decision governs one component and is filed under it. A spec usually crosses components, so it is
filed by type and names its components inside itself. A spec has one of five types: a `flow` an actor
walks through, a `rule` that always holds, the `lifecycle` of one entity, a `process` an outside event
triggers, or a `quality` target that qualifies another spec.

"We looked at this and there is nothing to decide" is a decision too, written like any other. Without
it, a reader cannot tell "nobody looked" from "someone looked and it does not apply".

### 2. Find, or create, its place (`level add`)

The record goes into the level its subject belongs to. Search the store first — the
[find what governs a change](find-what-governs-a-change.md) flow — so the new record lands next to the
ones it relates to rather than duplicating one. If the level does not exist yet, create it with
`level add`, which insists on a description of when a reader should descend into it. Exact syntax:
[`level add`](../reference/cli-store.md#level-add).

### 3. Write its body

The body is prose, written by the person or the agent doing the work:

- **A decision** has four sections: the context that forced a choice, the decision itself, the
  alternatives rejected and why, and the consequences accepted. With no rejected alternative there was
  no choice, only a rule someone wrote down. Not sure how to make it checkable? The verification
  catalogue (`verification`) says what such a decision needs to contain to be verifiable.
- **A spec** has a short purpose, the sections its type asks for (a numbered main flow, branches
  anchored to the step they fork from, states and transitions, a trigger…), and scenarios — each a
  given, a when and a then. Scenarios are what make a spec verifiable, and each one becomes an anchor
  other things can point at by name.

Exact sections and frontmatter: [Decision record format](../reference/record-decision.md),
[Capability spec format](../reference/record-spec.md),
[`verification`](../reference/cli-store.md#verification).

### 4. Write it (`record write`)

The whole record goes in at once: its title, its one-line description, its status (`accepted`, or
`pending` when the question is deliberately left open), its relations, and its body. openrecord runs
the same checks `validate` runs before anything touches the disk — frontmatter present, every named
component, actor and related record existing, the sections its type requires, branches anchored to
steps that exist, no two anchors colliding, no dependency cycle. If anything fails, nothing is written
and the reply lists the same findings `validate` would. Writing over an existing record is allowed,
unless that record was edited by hand since its last write: then the write refuses rather than
laundering the edit into a fresh hash.

On success, the reply also says what the new record touches: a spec's anchors and the decisions that
serve it, or a decision's dependents — the decisions that only make sense while this one holds. None of
it blocks; it is there so whoever just changed something can see what else may need a second look.
Exact syntax: [`record write`](../reference/cli-store.md#record-write).

### 5. Check it against its neighbours

Writing a record without reading the others already there is how two records end up contradicting each
other. The `openrecord-reconcile` skill takes the record just written as its anchor and compares it to a
small neighbourhood — see [check a record is still true](check-a-record-is-still-true.md).

### 6. Change it later (`record edit`)

A record is changed one section at a time, named by its heading — never by line number, which a stale
view of the file would get wrong. openrecord swaps the section, revalidates the whole record, and
writes only if it still holds; it refuses outright if the record was edited by hand since its last
write. Exact syntax: [`record edit`](../reference/cli-store.md#record-edit).

When new work contradicts an accepted decision, the decision is edited in place: the new choice
replaces the old one, the old one moves into the alternatives, and git carries the history. There is
no "superseded" status and no second file. A question left open is marked `pending`, which settles
nothing and constrains nothing.

### While a run task is in progress

A run's task implements what the records already say, so it may not change them. While any task is in
progress, writing or editing a record is refused **in that run's worktree**; in the main checkout it
works as usual, which is how a person answers a run's open questions while the run keeps going. See
[implement under a run](implement-under-a-run.md).

## Related

- Before: [Find what governs a change](find-what-governs-a-change.md).
- After: [Check a record is still true](check-a-record-is-still-true.md),
  [Implement under a run](implement-under-a-run.md).
- Why: [Two kinds of record](../rationale/two-kinds-of-record.md),
  [Integrity hashes](../rationale/integrity-hashes.md),
  [A framework that never decides](../rationale/a-framework-that-never-decides.md).
- Exact data: [Decision record format](../reference/record-decision.md),
  [Capability spec format](../reference/record-spec.md), [Store commands](../reference/cli-store.md),
  [Store layout](../reference/store-layout.md).
