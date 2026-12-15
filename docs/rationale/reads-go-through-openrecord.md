# Why an agent reads a record only after openrecord hands it over

<!-- summary: Why an agent reads a record only after an openrecord command hands its path over. -->

## Context

`search` exists so an agent finds the records that govern its work in a way that can be measured and
improved. Nothing made the agent use it: the guard let every read through, so an agent could walk
`.openrecord/` with `cat`, `grep`, `find` or its own file tools instead. Real sessions did exactly that.
On the MediCore fixture, before the `openrecord-ask` skill, 27 of 30 sessions never ran a search
(`fixtures/medicore/benchmarks/search/2026-12-06-sessionbench.json`). On `shop`, with the skills telling them
to search, every one of 60 sessions searched and then still opened the store by itself, 1.8 times per
session with questions and 4.7 with tasks (`fixtures/shop/benchmarks/search/2026-12-07-sessionbench*.json`).
The answers were right; what was lost is that none of those reads went through a query, so nothing
recorded what the agent looked for and nothing of it could improve `search`.

## Decision

A record's body is read only after an openrecord command handed that path to the session:

- A `search`, or an `impact --files` ranked against a task, grants nothing when it runs. Its review
  does: `review mark` grants the search's session each served record it marks `governs` or
  `contradicts`, and marking one `unrelated` again takes it back. The discarded records are never
  granted: the target is among the served 98% of the time on MediCore (`reviewbench`), and opening the
  discarded ones would be walking the store again.
- An `impact --files --for-review` grants what it hands over: a session of its own already reviewed it
  ([why](a-reviewer-session-in-impact.md)).
- `impact` without a task, for a record's neighbourhood or for `--files`, grants nothing: it only
  lists. A record it lists is read through a search that serves it and a review that marks it.
- An open run's plan is readable by any session while the run is open: a run spans sessions, and its
  plan comes from the roadmap or a chosen scope, never from a search.
- A path the person writes in a message is granted too (the person chose it).
- `map` grants nothing: it lists whole levels, which would grant a large set nobody searched for.

The hand-outs are grants, kept per Claude Code session in the main checkout. The guard checks them on
every read of a record, and denies searching a folder of records directly. Subagents share their
session's id, so they inherit its grants. There is no `show` command: it would change where an agent
reads from without making it search first.

### Reading follows the review

At first a search granted its served records as soon as it ran, and the skills asked the agent to mark
each one from its `part` before opening any. Agents did not wait. In the lab scenario for designing a
task (`e2e-ai/scenarios/28-design-searches.md`, run in `orlab` on a small `shop`), one run read five
records before marking the reviews; after `design.md` was corrected to say "mark every served record
from its part before opening any", the next run still read records with `cat` right after a first-look
search, before the design's searches were reviewed. A verdict given after the record was read is no
longer a judgement from the part, so the review stops measuring what the ranking served, and a record
read before it is judged is read whether it governs or not. The person chose to have the guard enforce
it rather than ask again: reading a served record now needs its verdict.

`review mark` keeps one grant per search and rewrites it from the search's current verdicts, so the
grant always says what the review says. An `unrelated` record is not read: reading it would be the
walk the review exists to replace. `contradicts` is granted with `governs`, because a contradiction is
resolved by reading the record, not by its part.

### Every verdict says why {#every-verdict-says-why}

A verdict alone does not say what was judged. In run `20261213T003335Z` of
`e2e-ai/scenarios/28-design-searches.md` the whole-store search served the orders rule and the agent
marked it `unrelated`; the design never mentioned it, and nothing in the review said why it was ruled
out. An `unrelated` mark is where that matters most: it is the verdict that keeps a record from being
read, so it is the one a person most needs to be able to question. Asking for the reason in the
guidance alone is the approach the lab runs above already showed agents skipping. The person chose a
check in the binary: `review mark` takes one record and a required one-line `--reason`, stored next to
the verdict and shown by `review status`. One record per mark, so each reason belongs to one verdict.

The binary checks that the reason is there and is one line, never whether it is right: judging the
reason would be a judgement, which openrecord leaves to the agent and the person
([a-framework-that-never-decides](a-framework-that-never-decides.md)). A reason that says nothing still
passes; what the check buys is that every verdict has a sentence someone can read and disagree with.

### Impact only lists

An unranked `impact` used to grant every record its output named. With searches granting only through
their review, that left a way to read without any review. The lab took it: in run
`20261212T203721Z` of `e2e-ai/scenarios/28-design-searches.md` the agent piped every search
(`openrecord search ... 2>&1 | head -60`), so each call stayed inside the guard's OS sandbox, which has
no network (`docs/reference/cli-claude-code.md#protect`); every search failed with
`embeddings-unavailable`, whose message pointed only at `embeddings status`. The agent then ran an
unranked `impact --files` and read the records it chose by their descriptions, with nothing reviewed.
Runs with the `openrecord` call on its own searched fine. The person chose that every read of a record
goes through a review, the agent's own or, since 2026-12-15, the one `impact --for-review` has done:
`impact` without a task now grants nothing, and a failed model request says the call may have stayed in the sandbox and to run
the `openrecord` command on its own. Grant files an older `impact` wrote are still honoured.

## Alternatives

- **A token `search` prints and the agent presents.** The agent reads with `Read` or `cat`, which cannot
  carry a token to the guard; the guard only sees the path. The stored grant is the token, without the
  agent carrying it.
- **Leave reads open and rely on the skills.** The `shop` runs show agents that load the skill, search,
  and read the store directly anyway.
- **Grant the discarded records too.** They are most of the store on every search.
- **Grant the served records when the search runs, and ask for the review first.** The lab runs above
  show agents reading before reviewing anyway.
- **Ask for the reason in the guidance only.** The skills already asked to judge from the part before
  reading, and agents did not; a required flag cannot be skipped.
- **Mark several records per call with one reason.** The reason would no longer belong to one verdict.
- **Keep the unranked `impact` grant.** It is a list chosen by declared relations, not by a query, and
  the lab showed it used as the way around a failed search.
- **Never take a grant back.** Simpler, but then a record marked `governs` by mistake stays readable
  after the review says it does not apply, and the grant no longer matches the review.

## Consequences

- Every record an agent reads traces back to a reviewed search, a run or the person.
- A skill that reads a served record marks it first, even where every verdict is not required
  (`openrecord-ask` marks only the records it reads).
- Blocking a legitimate read is now possible: a record the agent knows about but was never handed is
  denied, and the message names the command that hands it over. This reverses the earlier rule that a
  read was never blocked.
- `Glob` and listing file names are still allowed; how the store is navigated is a separate question.
- Only with the guard installed (`protect`); without it nothing is enforced.
- What an agent may read, and what to do when a read is denied, is written once in
  `deploy/_shared/reading-records.md`, which every skill and subagent that reads records reads first.
