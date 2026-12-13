---
name: openrecord-ask
description: Answer a question about what a project's durable records say — what was decided about some area, why something is the way it is, whether an approach is allowed, which behaviour a spec promises — with the paths of the records that answer it. USE THIS SKILL when someone asks about the decisions or specs of a project that has an `.openrecord/` store and there is no code change to make. Not for changing code (that is `openrecord-consult` first), not for asking for a change ("I want the system to have workers" is `openrecord-capture`, then `openrecord-reconcile`), and not for what depends on a given record (`openrecord impact`, through `openrecord-consult`).
---

# Answer from the records

Someone wants to know what the project already settled. The answer is in `.openrecord/`, written once,
deliberately; your job is to find the records that answer the question and say what they say, with
their paths, so the answer can be checked.

## The presence gate — read this first

**If there is no `.openrecord/` directory, or it is empty, this skill does not apply.** Answer as if
openrecord were not installed: no mention of records, no offer to create a store.

## When this is not a question

- **A change to make** — "add a retry to the mail sender", "refactor the scheduler": that is
  `openrecord-consult` before touching code.
- **A change to decide** — "I want the system to have workers", "let's move to microservices": that is a
  new or changed record, `openrecord-capture`, whose draft `openrecord-reconcile` checks against the
  store. You may answer what is decided today on the way there, but writing nothing is this skill's
  rule.
- **What depends on a record**, or what changing one would affect: `openrecord impact <path>`. It lists
  them and hands none over; reading one still goes through the search below and its review.

## The walk

**1. Search.** Read `{{OPENRECORD_SHARED}}/search.md` and follow it: it says how to call `search` and
how to read what it returns. Here:

- `--context` is the question, restated as what it is about in one line;
- `--question` asks what a record answering it would say, in the store's words, not the asker's — a
  vague question ("why do some users get blocked?") becomes the subject it is about ("how many
  requests may one client send"); give one `--question` per angle the question has;
- `--literal` is the names and domain terms the question rests on;
- the scope is the whole store: leave `--for` out. A record that answers may be filed under any
  component, including a system-wide one.

```
openrecord search --literal "rate limit" \
  --question "how many requests may one client send" \
  --context "why do some users get blocked after many requests?"
```

Run a second search with other wording when the first serves nothing that answers; one question can
need two.

**2. Judge from the parts.** Each served record's `part` is its section closest to the question. Decide
from it which records answer, which only touch the subject, and which have nothing to do with it. Only
the ones that answer get a mark, `openrecord review mark <id> <path> --verdict governs --reason "<one
line>"` — one record per mark, the reason saying what in the part answers the question
(`{{OPENRECORD_SHARED}}/review.md`): the mark is what lets you read them. The rest need no verdict — reviewing every served record is for searches done
before a change, where later work builds on the verdicts. Here the verdict is the answer itself.

**3. Read the ones that answer, whole**, from `.openrecord/<path>`. A part was enough to choose a record,
not to quote it: the reason, the alternatives turned down and the scenarios are elsewhere in the file.
Before the first read, read `{{OPENRECORD_SHARED}}/reading-records.md` and follow it: only the served records you marked
`governs` are yours to read.

**4. When the search does not settle it, descend.** No search proves an absence. If the answer is still
missing, or the question is "is there anything about X", go down the levels with `openrecord map`
(`openrecord map --for decisions/<component>`, then its concerns) and read the indexes that own the
subject. Say which levels you read. A record `map` lists is not handed to you: to read one, search for
it limited to that level (`openrecord search --for <level> --context "<the question>"`).

## Say what you found

Answer the question first, in plain words, then the records behind it:

```
Requests are limited at the gateway, per client, at 60 a minute; a handler never counts requests
itself. A client over the limit gets 429 with Retry-After.

From:
- decisions/api/security/rate-limits/at-the-gateway.md   [accepted]
  The limit lives in the gateway, because only it sees a client's total across endpoints.
- specs/rule/usage-limits.md                              [accepted]
  60 requests a minute per client; 429 with Retry-After.

Touches the subject, does not answer it:
- decisions/api/security/throttling.md — slowing abusive clients down, not counting requests.
```

- **Status matters.** An `accepted` record settles the question; a `pending` one says it is still open
  — say so rather than presenting it as decided. Say when two records seem to disagree, with both
  paths; resolving it is `openrecord-reconcile`'s job.
- **Nothing found is an answer too**, stated with what you searched and which levels you read: "nothing
  in the store decides this" is useful only when the reader can see how hard you looked.
- **Answer from the records, not from the code or from what is usual.** When the store is silent and
  you add what the code does or what is common practice, say that it is not from the records.
