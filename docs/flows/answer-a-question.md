# Answer a question from the records

<!-- summary: Answering what the project already settled (a decision, a reason, what a spec promises) from the records. -->

You are in this flow when someone asks what the project already settled — what was decided about an
area, why something is the way it is, whether an approach is allowed, what a spec promises — and there
is no code to change. The `openrecord-ask` skill runs it. openrecord finds and ranks the records; saying
what they answer stays a reading job for the agent, and its answer carries the paths so it can be
checked.

A change to make is [Find what governs a change](find-what-governs-a-change.md) instead; a change to
decide ("I want the system to have workers") is [Write a record](write-a-record.md), whose draft is
reconciled against the store before it lands.

## Flow

```mermaid
flowchart TD
    Q["A question about what the project decided"] --> R["Restate it: what it is about, in the store's words"]
    R --> S["search: wording, meaning and a ranking against the question, over the whole store"]
    S --> P["Read each served record's part: its section closest to the question"]
    P --> J{"Do some records answer it?"}
    J --> |"Yes"| F["Mark those records governs, then read them whole"]
    J --> |"No: search again with other wording, or descend with map"| S
    F --> A["Answer in plain words, then the records behind it, with their status"]
    J --> |"Still nothing after descending"| N["Say nothing decides it, and what was searched and read"]
```

### 1. Search (`search`)

The question is restated as what it is about: `--context` is the question, in one line, `--question`
asks what a record answering it would say in the store's words, once per angle — a vague question is
rewritten into its subject here — and `--literal` is the names and terms it rests on. The scope is the whole store: a record that
answers may be filed under any component. The search is stored like any other, but only the records
read are marked, `governs`: the mark is what lets the agent read a served record, and marking every one
is for searches made before a change, where later work builds on the verdicts.
Exact syntax: [`search`](../reference/cli-find.md#search).

### 2. Judge from the parts, read the ones that answer

Each served record's `part` is its section closest to the question; from it the agent picks the records
that answer, the ones that only touch the subject, and the ones that do not apply, marks the first group
`governs` with [`review mark`](../reference/cli-find.md#review-mark), one record per mark with a one-line
reason saying what in the part answers, and reads it whole from
`.openrecord/<path>`.

### 3. When the search does not settle it, descend (`map`)

No search proves an absence. When nothing answers, or the question is whether anything exists about a
subject, the agent goes down the levels that own it with [`map`](../reference/cli-store.md#map) and
reads their indexes, and says which ones it read.

### 4. Answer

The answer comes first, in plain words, then the records behind it with their status: an `accepted`
record settles the question, a `pending` one says it is still open. Two records that seem to disagree
are named together; resolving them is reconcile's job. When the store says nothing, the answer says so,
with what was searched and read.

Why questions and changes are separate skills:
[`../rationale/ask-is-separate-from-consult.md`](../rationale/ask-is-separate-from-consult.md).
