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

- `search` grants its served records, never the discarded ones: the target is among the served 98% of
  the time on MediCore (`reviewbench`), and opening the discarded ones would be walking the store again.
- `impact` grants every record its output names, except the one it was asked about, which the agent
  named itself.
- An open run's plan is readable by any session while the run is open: a run spans sessions, and its
  plan comes from the roadmap or a chosen scope, never from a search.
- A path the person writes in a message is granted too (the person chose it).
- `map` grants nothing: it lists whole levels, which would grant a large set nobody searched for.

The hand-outs are grants, kept per Claude Code session in the main checkout. The guard checks them on
every read of a record, and denies searching a folder of records directly. Subagents share their
session's id, so they inherit its grants. There is no `show` command: it would change where an agent
reads from without making it search first.

## Alternatives

- **A token `search` prints and the agent presents.** The agent reads with `Read` or `cat`, which cannot
  carry a token to the guard; the guard only sees the path. The stored grant is the token, without the
  agent carrying it.
- **Leave reads open and rely on the skills.** The `shop` runs show agents that load the skill, search,
  and read the store directly anyway.
- **Grant the discarded records too.** They are most of the store on every search.

## Consequences

- Every record an agent reads traces back to a search, an impact query, a run or the person.
- Blocking a legitimate read is now possible: a record the agent knows about but was never handed is
  denied, and the message names the command that hands it over. This reverses the earlier rule that a
  read was never blocked.
- `Glob` and listing file names are still allowed; how the store is navigated is a separate question.
- Only with the guard installed (`protect`); without it nothing is enforced.
- What an agent may read, and what to do when a read is denied, is written once in
  `deploy/_shared/reading-records.md`, which every skill and subagent that reads records reads first.
