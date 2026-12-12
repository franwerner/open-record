# Searching the records

What every `openrecord search` has in common: how to call it and how to read what it returns. The skill
that sent you here says what goes in `--context` for its job, and what to do with the result.

## The call

```
openrecord search --literal "rate limit" \
  --question "how is a request limit applied to an endpoint" \
  --question "who decides when a client is blocked" \
  --context "adding a per-user rate limit to the signup endpoint"
→ { "id": "20261004T153012Z-a1b2c3", "model": "typesafe/jev-1.13-20260917",
    "records": [
      { "path": "decisions/api/security/rate-limits/at-the-gateway.md",
        "literal": { "terms": ["rate limit"], "line": 12, "text": "...", "hits": 6 },
        "part": { "line": 1, "text": "Rate limiting is applied at the gateway\nRequest limits are..." } },
      { "path": "decisions/api/security/throttling.md",
        "part": { "line": 14, "text": "## Decision\n\nThrottled clients receive 429..." } } ],
    "discarded": [ "decisions/api/data/queries.md" ], "omitted": 0 }
```

- **`--for`** is the scope, and it is optional: without it the search covers the whole store, every
  spec and every component's decisions. That is the default to use — the components are parts of one
  project, and a decision filed under a system-wide component governs the others too. Narrow with
  `--for` only when the question or the work clearly belongs to some components. It is repeatable, and
  the scope is the union: `--for decisions/api --for specs` is the `api` component's decisions plus
  every spec; `specs` is every spec and a bare `decisions` every component's decisions.
- **`--literal`** is exact wording you expect a record to use: a name, a term of the domain, a value.
  Repeatable, 1 to 10 terms.
- **`--question`** is a question to the records, in the words a record answering it would use — not
  the words of whoever asked. A vague request is worth rewriting here into what it is about. Repeatable,
  1 to 10: give one `--question` per angle of what you are looking for; each record is found by
  whichever question fits it best.
- **`--context`** is one line: the task every record in scope is ranked against; the skill that sent
  you here says which text that is.

Behind the scenes, an embeddings model compares every `--question` with every record in scope, section by
section and scenario by scenario, and a small ranking model (Jev) scores every record in scope against
`--context`, from its title and description only — record bodies go to the embeddings model, never to
Jev. Both are reached over OpenRouter.

Every call requires `OPENROUTER_API_KEY` — there is no degraded mode. When it fails with
`embeddings-unavailable` or `jev-unavailable`, the `openrecord-setup-search` skill sets it up.

## Reading the result

`records` is what was served: the top-ranked ones, plus anything either search mode hit directly,
highest-ranked first. `discarded` is everything else in scope, so nothing silently vanishes.

A served record carries `literal` and/or `semantic` when one of those modes hit it directly; a record
served on ranking alone carries neither. Every served record carries `part`: its section closest to
whichever `--question` it matches best, whole — what you judge it from. A `literal` hit is one entry per file, never per line —
`hits` says how many lines matched, which is the difference between *mentioned once in passing* and
*this is what the record is about*.

**Every hit `search` returns is a file, never a level.** `records` and `discarded` only ever name
records — a group cannot appear in either. Descending by level is `openrecord map`'s job; every path
`search` gives you is a record file, read at `.openrecord/<path>`: the served ones may be read, the
discarded ones not (`{{OPENRECORD_SHARED}}/reading-records.md`).

**Every search is stored** under its `id`, so its served records can be marked later with
`openrecord review mark` — whether that is required is the calling skill's rule, not this file's.

## What a search cannot tell you

**No search proves an absence.** Whatever you searched with, coming back empty tells you that you did
not find something, never that there is nothing to find. Coverage — *has everything been accounted
for* — comes from reading the indexes on the way down (`openrecord map`), because a record that never
surfaced in a search leaves no trace of its absence. Search is for locating quickly. It is never the
evidence that nothing was missed.
