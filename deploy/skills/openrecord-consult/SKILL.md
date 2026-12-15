---
name: openrecord-consult
description: Find which durable records govern code before changing it. USE THIS SKILL before editing, adding, or refactoring any file in a project that has an `.openrecord/` store — before the first edit, not after. Also when asked what governs a specific file you are about to work on. A question about what was decided, why, or whether something is allowed, with no change to make, is `openrecord-ask`'s job. And before changing, retiring or re-evaluating a record itself — when asked what depends on a record, or what changing or replacing one would affect. Continuing, resuming or picking up an openrecord run is not this skill's job: that is `openrecord-implement`.
---

# Consult the records before you write

A project with an `.openrecord/` store has already decided things about the code you are about to
touch. Those decisions were made once, deliberately, and the point of writing them down was that the
next person would not have to guess or re-litigate them.

You are that next person.

## The presence gate — read this first

**If there is no `.openrecord/` directory, or it is empty, this skill does not apply.** Behave exactly
as if openrecord were not installed: no guard, no warning, no mention. Do not tell someone their
project is missing records it never had, and do not offer to create a store because you noticed one is
absent.

An empty store is a project that has not adopted this. That is a legitimate state, not a gap.

## If an openrecord run is in progress

If `openrecord run list` shows an open run, or the person asks to continue one, this is not this skill's
job: use `openrecord-implement`, which owns the whole run — starting it, resuming it and closing it. This
skill stays what its name says: a consultation of what governs the code, which `openrecord-implement` itself
uses inside a run.

## Before changing a record itself

The walk below is for code. When what you are about to touch is a **record** — editing it, changing
its status, retiring it — or when you are asked what depends on or is affected by one, skip the walk
and ask the binary directly:

```
openrecord impact decisions/api/security/rate-limits/at-the-gateway.md
```

It follows every declared, validated link one hop — `qualifies`, `serves`, checks, annotations — and
`depends-on` as a full chain in both directions, so what is affected is read off the store instead of
guessed from memory or a search that cannot prove it found everything. It lists those records; it does
not hand any of them over. To read one, find it with a search and mark it in that search's review, as
step 2 below does.

## The walk

**1. Which decisions and specs govern these files?**

```
openrecord impact --files src/api/handlers/user.go
→ { "files": { "src/api/handlers/user.go": ["api"] },
    "decisions": { "api": [
      { "path": "decisions/api/security/rate-limits/at-the-gateway.md", "status": "accepted",
        "description": "...", "verified_by": [...], "annotated_in": [...] } ] },
    "specs": [
      { "path": "specs/flow/checkout/place-an-order.md", "components": ["api"], "status": "accepted",
        "description": "...", "verified_by": [...], "annotated_in": [...], "scenarios": {...} },
      { "path": "specs/rule/usage-limits.md", "components": ["api"], ... } ] }
```

Pass every file you are about to touch in one call — `--files a.go b.go`, several at once — so whatever
is shared across them comes back once, not duplicated per file. If it reports an error (an
`error`-severity finding anywhere in the store), stop and say so — a neighbourhood built on top of a
broken store is not trustworthy, and resolving by guesswork instead defeats the whole mechanism.

**It answers both halves in one call.** `files` names every declared component whose path contains
each file — not only the most specific; a component declared as `.` (root) governs everything by the
same mechanism a narrower one does, so both can apply at once. `decisions` is every decision filed
under one of those components; `specs` is every capability naming one of them, plus any quality spec
that qualifies one of those capabilities even if it names no component in common — those relations
cannot be resolved from a path alone, which is why they are not part of `files` itself. Each decision
and spec already carries its own `verified_by`, `annotated_in` and (when it has anchors) `scenarios` —
not raw candidates you still have to open to know whether they apply.

**It lists; it hands nothing over.** A record `impact` names is not yours to read: reading one needs it
served by a search — `openrecord search`, or `openrecord impact --files` ranked with `--context` and
`--question` — and marked `governs` or `contradicts` in that search's review, or handed over by
`openrecord impact --files --for-review`, which reviews them itself. How to
call either one is in `{{OPENRECORD_SHARED}}/search.md`; how to review is in
`{{OPENRECORD_SHARED}}/review.md`.

If `impact --files` reports no owner at all for a path (`[]`), that path is outside every declared
surface — a gap worth saying, not a reason to guess which component it belongs to.

Before editing, also run `openrecord compliance status --files <the same files>` (task 14): it shows,
among the records that govern what you are about to touch, which ones are `outdated` (edited since the
code last satisfied them), `possibly_stale` (their code changed and nobody looked again), or `blocked`
— worth knowing before you add to that code, not just after.

**2. Search — always, even when step 1 answered.** `impact` only reaches what is filed under the
components that contain your files; a record about the same work filed elsewhere — under another
component, or under a system-wide one — only `search` finds. Before the call, read
`{{OPENRECORD_SHARED}}/search.md` and follow it: it says how to call `search` and how to read what it
returns. Here, `--context` is the work you are about to do, as the one context line search.md describes, and the scope is the
whole store — leave `--for` out — unless the work clearly stays inside a few components; then name
those and `specs`. When there are no files yet, this step is where the walk starts.

```
openrecord search --literal "rate limit" \
  --question "how is a request limit applied to a new endpoint" \
  --context "adding a per-user rate limit to the signup endpoint"
```

**Every search is stored, and reviewing it is not optional.** Before marking anything, read
`{{OPENRECORD_SHARED}}/review.md` and follow it: it says how to judge each served record from its
`part`, how to mark it, and when its file may be read. Here, a verdict means:

```
openrecord review mark 20261004T153012Z-a1b2c3 \
  decisions/api/security/rate-limits/at-the-gateway.md --verdict governs \
  --reason "sets where request limits are applied, which the new signup limit must follow"
```

`governs` — the record decides how this work must be done; `contradicts` — the work as planned goes
against it; `unrelated` — it surfaced but has nothing to say about this work. Mark **every** record in
`records`, in the order served.

**Do not proceed with the work until `openrecord review status ID` exits 0.** While any served record
still lacks a verdict, this is unfinished, not optional — the review is what turns a list of hits into a
judgment that survives past this conversation, and skipping it leaves every one of them unread.

**3. Read the ones that govern you.** Fully, from their files (`.openrecord/<path>`): the part was
enough to decide that a record governs, not to work within it. A record is prose written to be
understood, not scanned. Before the first read, read `{{OPENRECORD_SHARED}}/reading-records.md` and follow it: you read what
your review marked `governs` or `contradicts`, never a folder of records and never a record `impact`
only listed.

**4. Check each one against the code in front of you.** Only the ones you just decided govern this
work — one or two, never everything that surfaced.

You are holding both sides already. The record is open, and the file you came here to change is the
reason you opened it. Saying whether they still agree costs one more look at something you are
reading anyway, and this is the only moment it is free: nobody runs a consistency pass over a store
on a quiet afternoon, which is why a store drifts in the first place.

**Report it; do not act on it.** A record that no longer matches the code does not block your work
unless your work depends on that gap. It is a finding somebody needs, and it goes in the block
below next to everything else you found.

**Keep it to what the file in front of you shows.** This is a glance, not an audit — one claim, the
line that supports or contradicts it. When the answer is not visible in the code you are already
reading, say it is not visible and move on. Stretching this step into a claim-by-claim pass over a
whole record is how a walk stops being run at all, and that pass is a skill of its own anyway.

**Checks are not this skill's job.** Every code change goes through a run task (issue 19), and
`openrecord run task done` runs the checks that apply to it and refuses to close while one fails. To run
them by hand anyway, outside a run, `openrecord check run --files <files>` still exists — the fix for a
failure always belongs in the code, never in the check, its script or the record behind it.

## Surfacing is not governing

The steps above produce **candidates**, deduplicated by path. They speak the store's own paths — a hit
from one is comparable with a hit from another without conversion, whichever half of `search` found it.

They find different things, which is why none of them travels alone:

| | Finds | Misses |
| --- | --- | --- |
| `impact --files` | Every decision and spec whose declared containment covers the file(s) — the only one that *enumerates* by declared relation. | Anything about the same area that is not reachable by component or `qualifies` — a record filed elsewhere because of an earlier author's different judgement call. |
| `search` | Exact wording (`--literal`), meaning (`--question`, one per angle), and a ranking of everything in scope against `--context`. | Nothing in scope — ranking can leave a low-scoring record out of `records`, but it is always in `discarded`, never gone. |

**Then comes the part no command can do: deciding which of them actually governs your work.** A record
can surface in every one of them and still not apply. Making that call needs the work in view — which
files, what change — and that is yours.

## Say what you found

End the walk with this stated, not just held in your head:

```
Governs this work:

- decisions/api/security/rate-limits/at-the-gateway.md        [accepted]
  Constrains you: the limit lives in the gateway; do not add per-handler checks.
  Surfaced by: impact --files (src/api/handlers/user.go)
  Still true of the code: no — src/api/handlers/users.go:88 keeps a counter of
  its own. Reporting it, not resolving it.

- specs/rule/usage-limits.md                                  [accepted]
  Constrains you: 60 req/min, 429 with Retry-After.
  Surfaced by: search --literal "rate limit" (20261004T153012Z-a1b2c3)
  Reviewed: governs
  Still true of the code: yes — src/gateway/limiter.go:41.

Looked at, does not apply:
- decisions/api/data — queries and the storage model; nothing there touches request limits.
```

Five things make this worth writing rather than holding in your head:

- **"Constrains you"** says what you may not do. It is not a summary of the record — a summary makes a
  reader work out the consequence themselves, and they will not.
- **"Surfaced by"** says how it was found, which is how much weight it carries. A record found by
  descending into the concern that owns your work is stronger evidence than one a search ranked highly.
- **"Reviewed"** is the verdict `review mark` recorded for anything surfaced by `search` — `governs`,
  `contradicts`, or `unrelated`. It is not your own restatement; it is what the review step above
  produced, and a record with no `Reviewed` line here is one the walk has not finished with yet.
- **"Looked at, does not apply"** is the only thing separating *does not apply* from *nobody looked*.
  Leave it out and a reader cannot tell which happened, so they have to redo the walk.
- **"Still true of the code"** is the one line nobody else is positioned to write. It gets recorded
  here because you had the record and the file open at the same time, which is a coincidence worth
  spending: a `no` that goes unsaid here is a store that keeps reading as settled while the code has
  already moved on.

## What to do with what you find

**A record with `status: accepted` governs you.** Build within it.

**A record with `status: pending` settles nothing.** Someone explicitly said this is undecided, so it
constrains nothing. Do not treat it as a constraint, and do not treat it as permission either — if your
work depends on that question being settled, that is worth saying.

**Specs are behaviour, decisions are construction.** If you are changing what a user observes, the spec
is your contract. If you are changing how it is built, the decision is.

## When your work contradicts an accepted record

This is the one thing that stops.

**What the walk turns up is not this.** Code that already contradicts a record was contradicting it
before you arrived and will keep doing so if you walk away — that is a finding, and it belongs in
the block above with everything else you found. What stops you is narrower: the change *you are
about to make* cannot coexist with a record that governs it.

**Stop that line of work** — not everything, only what depends on the conflict — and surface it with
both sides in view:

```
STOPPED: adding the limit inside the /users handler

What the record settles:
  decisions/api/security/rate-limits/at-the-gateway.md   [accepted]
  Rate limiting is applied at the gateway, not in each handler.
  Its reason: a per-handler limit cannot see a client's total across endpoints.

What the work requires:
  A different limit for /users than for the rest of the API.

Why both cannot hold:
  The gateway does not distinguish endpoints; doing this there requires that it does.

Ways forward:
  A. Extend the gateway to per-route limits. Touches the gateway; the record still holds.
  B. Make an exception in the handler. Contradicts the record; it would have to be edited.
  C. Leave it global. The /users requirement goes unmet.

Recommendation: A.
```

Arriving with *"this conflicts, what do I do?"* puts the whole problem back on the person. Arriving with
both sides and their reasons lets them decide in one step — which is the difference between stopping
usefully and just stopping.

**Never resolve it on your own.** A record was ratified by a person; overriding it silently makes the
store a lie, and everyone downstream keeps trusting it. Resolving it alone and reporting afterwards is
not a consultation — it is a decision you took and then announced.

If the record turns out to be wrong or stale, that is a fine outcome. It is just not yours to conclude
alone.
