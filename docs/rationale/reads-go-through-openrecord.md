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
- An unranked `impact` grants every record its output names, except the one it was asked about, which
  the agent named itself.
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

## Alternatives

- **A token `search` prints and the agent presents.** The agent reads with `Read` or `cat`, which cannot
  carry a token to the guard; the guard only sees the path. The stored grant is the token, without the
  agent carrying it.
- **Leave reads open and rely on the skills.** The `shop` runs show agents that load the skill, search,
  and read the store directly anyway.
- **Grant the discarded records too.** They are most of the store on every search.
- **Grant the served records when the search runs, and ask for the review first.** The lab runs above
  show agents reading before reviewing anyway.
- **Never take a grant back.** Simpler, but then a record marked `governs` by mistake stays readable
  after the review says it does not apply, and the grant no longer matches the review.

## Consequences

- Every record an agent reads traces back to a reviewed search, an impact query, a run or the person.
- A skill that reads a served record marks it first, even where every verdict is not required
  (`openrecord-ask` marks only the records it reads).
- Blocking a legitimate read is now possible: a record the agent knows about but was never handed is
  denied, and the message names the command that hands it over. This reverses the earlier rule that a
  read was never blocked.
- `Glob` and listing file names are still allowed; how the store is navigated is a separate question.
- Only with the guard installed (`protect`); without it nothing is enforced.
- What an agent may read, and what to do when a read is denied, is written once in
  `deploy/_shared/reading-records.md`, which every skill and subagent that reads records reads first.
