# Find what governs a change

<!-- summary: Before changing code or writing a record: finding the records that already govern that part of the project. -->

You are in this flow before changing code, or before writing a record: something in the store may
already decide how this part works, and the work has to respect it. The `openrecord-consult` skill runs
it on its own before an edit. openrecord turns a file path into the place its records are filed, lets
you descend the store one level at a time, and ranks every record in scope against what you are about
to do — but deciding that a record governs the work stays a reading job for the person or the agent.

## Flow

```mermaid
flowchart TD
    F["A file you are about to change"] --> O["component owners: which surface owns it, and which specs name that surface"]
    O --> M["map: the levels and records under that surface, each with its description"]
    M --> D{"Does a level's description match the work?"}
    D --> |"Yes: descend into every level that matches"| M
    D --> |"Every matching branch reached records"| S["search: exact wording, meaning, and a ranking against the work, told what the descent already found"]
    S --> ST["The search is stored"]
    ST --> RP["Read each served record's part: its section closest to the questions"]
    RP --> RM["review mark: governs, contradicts or unrelated, with a reason"]
    RM --> RS{"review status: does every served record have a verdict?"}
    RS --> |"No"| RP
    RS --> |"Yes"| G{"Does an accepted record contradict the work?"}
    G --> |"Yes"| STOP["Stop that line of work: a person decides"]
    G --> |"No"| GO["Work within what governs it"]
```

### 1. Turn the path into a starting point (`component owners`)

Give openrecord the path you are about to change. It answers with the surface that owns it — the
declared directory that is the longest match — the level where that surface's decisions are filed,
and every spec that names that surface. A path no surface claims is reported as owned by nobody, which
is itself worth knowing: work outside every declared surface cannot be checked against anything.
Exact syntax: [`component owners`](../reference/cli-store.md#component-owners).

### 2. Descend, one level at a time (`map`)

`map` lists what hangs off one level — groups to descend into and records to open — each with its
title and description, and the status of each record so a `pending` one can be skipped. Read the
descriptions and descend into **every** level that matches the work, not only the best match. Handing
`map` a record instead of a level gets told to open it and where its level is. No counts are shown: the
descent reads what is there either way. Exact syntax: [`map`](../reference/cli-store.md#map).

### 3. Search what is left in scope (`search`)

The descent finds what is filed where you looked. `search` finds the rest: every record in scope — the
whole store unless you narrow it — is scored in one call by exact wording, by meaning — each record compared section by
section, and scenario by scenario, with the questions the agent asks, one per angle of the work —
and by a ranking model that reads each record's title and description against one line describing
the work. Tell it which records the
descent already found and it leaves them out. What it serves is the top-ranked records plus anything a
wording or meaning pass hit directly; everything else is listed as discarded — not ranked highly, but
not gone. A record's body goes only to the embeddings model for the meaning pass, never to the ranking
model.

The scope is the whole store unless the work clearly belongs to some components; a record filed under
a system-wide component governs the others too. When you remember the wording, the literal half is
the same call. Exact syntax: [`search`](../reference/cli-find.md#search).

No search proves an absence. Coverage comes from reading descriptions on the way down, never from a
query coming back empty — which is why the descent runs first. The search runs every time, even when
the descent found records: it is the only step that reaches a record filed under another component.
When there are no files yet, it is where the walk starts.

### 4. Review what was served (`review mark`, `review status`)

Every search is stored, so the review can be worked through and checked later. Each served record
comes with its **part**: the section of it — its title and description, a `##` section or one scenario —
closest in meaning to the questions asked, whole, with the line it starts at. Read the part and mark the record: it
**governs** the work, it **contradicts** it, or it is **unrelated**. Nothing has to be opened first.
Each mark is one record with a one-line reason saying why — the rule it sets for the work, or what it is
about instead — and the binary refuses a mark without one; `review status` shows each reason next to
its verdict ([why](../rationale/reads-go-through-openrecord.md#every-verdict-says-why)).
A record marked `governs` or `contradicts` may then be read from its own file in the store — the mark
is what hands it to the agent's session, and marking it `unrelated` again takes it back — so the verdict
always comes from the part first. The search is complete once every served record has a verdict; a discarded record can be marked
too, but never counts toward completion. Exact syntax:
[`search`](../reference/cli-find.md#search-serving-rule),
[`review mark`](../reference/cli-find.md#review-mark),
[`review status`](../reference/cli-find.md#review-status).

Surfacing is not governing: a served record matters only once someone has read it and said so. Why
the part is enough to decide on:
[`../rationale/search-needs-embeddings-and-jev.md`](../rationale/search-needs-embeddings-and-jev.md).

### 5. Act on what governs it

A record that governs the work is respected. One that contradicts the work, and is `accepted`, stops
that line of work: either the work adapts, or a person decides to change the record (see
[write a record](write-a-record.md)). A `pending` record settles nothing, so it never blocks anything.

While the consult skill has the governing records open, it also says whether each is still true of the
file being changed, with the line that shows it — the one moment that check costs nothing more.

### The shortcut from files: `impact`

When you already know the files and want everything that governs them in one answer — the decisions
filed under every surface containing them, every spec naming those surfaces, the quality specs that
qualify those specs, and which checks and tests cover each — ask `impact` for those files. Given a
record instead, it answers the record's full neighbourhood: what serves it, what depends on it, what
verifies it. It follows only links the store declares, never text that happens to match, and refuses to
answer over a store that does not validate. It lists those records and hands none over: reading one
takes a search, or `impact --files` given the work — ranked against it, or for review — that serves it
and a review that marks it `governs` or `contradicts`. For review, it hands every record of those
surfaces except the ones a filter model finds clearly unrelated to the work, so a general rule that
resembles no particular change still reaches the review. Exact syntax: [`impact`](../reference/cli-find.md#impact).

## Related

- Next: [Implement under a run](implement-under-a-run.md), [Write a record](write-a-record.md).
- Also: [Check a record is still true](check-a-record-is-still-true.md).
- Why: [Search needs embeddings and Jev](../rationale/search-needs-embeddings-and-jev.md),
  [Two kinds of record](../rationale/two-kinds-of-record.md),
  [A framework that never decides](../rationale/a-framework-that-never-decides.md).
- Exact data: [Search commands](../reference/cli-find.md), [Store commands](../reference/cli-store.md).
