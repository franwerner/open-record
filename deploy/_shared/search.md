# Searching the records

How to ask the records something and how to read what comes back: `openrecord search`, and
`openrecord impact --files` given a task. Both take the same inputs. Every skill and subagent that runs
either one follows this file; the skill that sent you here says what the search is for and what to do
with the result.

## Two searches, two reaches

- **`openrecord impact --files <files> --for-review --context ... --question ...`** has every
  record filed under the components that own those files, and the specs that name them, reviewed against
  the task, and hands over the ones that matter, already yours to read. Nothing is ranked away, so a general
  rule of those components (how errors are wrapped, how tests are named) still reaches you. Use it when the
  work touches code.
- **`openrecord search --context ... --question ...`** ranks the whole store. It answers a question, compares
  a record with the others, and is the only way to find a rule filed under a component that owns none of
  the files. Narrow it with `--for` only when the question clearly belongs to some components.

Designing a task runs only the first (`design.md`). When a skill sends you here for both, run them with the
same inputs. Only `search` uses `--literal`, and only its results
are yours to review (`review.md`); `impact --for-review` takes the context line and the questions.

## The context line: `--context`

One line: the task, what changes and where, in plain words. Jev scores every record in scope against it
from the record's title and description alone.

```
--context "Add Google sign-in to the login page, in src/accounts/auth/google.go"
```

Never paste a record body, a plan or several paragraphs here when the work is a task: Jev answers how
close a record is to this text, and a task is what you want records close to.

**One exception: comparing a record with the others.** When the question is *which records resemble
this one* — a duplicate of a candidate, a record that may contradict an anchor — the context is that
record itself: its title, description and body, pasted in whole. Measured on reconciling, scoring every
record against the anchor's own text reached recall 0.94; a sentence describing the job did not come
close.

## The questions: `--question`

Each `--question` is asked of the records' text, section by section, and each record is found by the
question it fits best. A change usually touches several kinds of rule, and one question can only ask
from one angle, so ask one question per angle — 1 to 10.

Find the angles with the concerns catalogue, never from the task's wording alone:

1. `openrecord concerns` lists the concerns — the kinds of decision a project files
   (`security`, `integration`, `data`, …). Walk them and keep each one this change touches. When unsure
   what a concern covers, `openrecord concerns <id>` prints its topics.
2. For each concern kept, write one question in the words a record answering it would use — the rule's
   words, not the task's.

```
--context  "Add Google sign-in to the login page"
--question "where the credentials of an external provider are kept"     # security
--question "how the system talks to a third-party service"              # integration
--question "what personal data is stored about a customer"              # data
--question "how a customer session is created and ended"                # domain-logic
--literal  "Google" --literal "OAuth"
```

A question in the task's words ("add Google sign-in") finds the records that talk about sign-in and
misses the rules that govern it from elsewhere: where secrets live, how external services are reached.
Asking in the rule's words is what reaches them.

When comparing a record with the others (the exception above), the questions are what that record is
about, in its own terms.

## The literal terms: `--literal`

Exact wording a record is likely to use: a name (`Stripe`, `OAuth`), a term of the domain, a value.
Repeatable, never split on commas: `search` takes 1 to 10, a ranked `impact` 0 to 10. A literal hit
says the record mentions the term, and `hits` how often.

## The call

Run `openrecord search` and a ranked `openrecord impact --files` each on its own: never piped into
another command, chained with `;` or `&&`, redirected, or inside a `$(...)`. Under the guard only a call
made entirely of `openrecord` leaves the OS sandbox, and the sandbox has no network: a piped or chained
call never reaches the models and fails with `embeddings-unavailable` or `jev-unavailable`. Read the
JSON from the command's own output.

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

- **`--for`** (search only) is the scope, and it is optional: without it the search covers the whole
  store, every spec and every component's decisions. It is repeatable, and the scope is the union:
  `--for decisions/api --for specs` is the `api` component's decisions plus every spec; `specs` is
  every spec and a bare `decisions` every component's decisions.
- **`--omit`** (search only) drops a record from the scope, such as the record being compared.

Behind the scenes, an embeddings model compares every `--question` with every record in scope, section
by section and scenario by scenario, and a small ranking model (Jev) scores every record in scope
against `--context`, from its title and description only — record bodies go to the embeddings model,
never to Jev. Both are reached over OpenRouter.

Every call requires `OPENROUTER_API_KEY` — there is no degraded mode. When it fails with
`embeddings-unavailable` or `jev-unavailable`, first make sure the call was `openrecord` alone (above);
if it was, the `openrecord-setup-search` skill sets it up. Never fall back to an unranked `impact` to
read records: it lists them and hands none over.

## Common mistakes

- **A record body or a plan in `--context` for a task.** Jev then ranks records by how much they look
  like that text, not by whether they govern the task.
- **Questions in the task's words.** They find what the task already names and miss the rules that
  govern it from other components.
- **One question for a change that touches several concerns.** Each concern left out is an angle no
  record will be found from.
- **Only `impact`, no `search`.** Rules filed under another component never reach you.

## Reading the result

`records` (`served` in a ranked `impact`) is what was served: the top-ranked ones, plus anything either search mode hit directly,
highest-ranked first. `discarded` is everything else in scope, so nothing silently vanishes.

A served record carries `literal` and/or `semantic` when one of those modes hit it directly; a record
served on ranking alone carries neither. Every served record carries `part`: its section closest to
whichever `--question` it matches best, whole — what you judge it from. A `literal` hit is one entry per file, never per line —
`hits` says how many lines matched, which is the difference between *mentioned once in passing* and
*this is what the record is about*.

**Every hit `search` returns is a file, never a level.** `records` and `discarded` only ever name
records — a group cannot appear in either. Descending by level is `openrecord map`'s job; every path
`search` gives you is a record file, read at `.openrecord/<path>`: a served one may be read once your
review marks it `governs` or `contradicts`, a discarded one never
(`{{OPENRECORD_SHARED}}/reading-records.md`).

**Every search is stored** under its `id`, so its served records can be marked later with
`openrecord review mark` — whether every one must be marked is the calling skill's rule, not this
file's. A record you want to read is marked in any case: the mark is what hands it over.

## What a search cannot tell you

**No search proves an absence.** Whatever you searched with, coming back empty tells you that you did
not find something, never that there is nothing to find. Coverage — *has everything been accounted
for* — comes from reading the indexes on the way down (`openrecord map`), because a record that never
surfaced in a search leaves no trace of its absence. Search is for locating quickly. It is never the
evidence that nothing was missed.
