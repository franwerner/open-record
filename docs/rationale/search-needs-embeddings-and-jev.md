# Why `search` embeds records itself and asks Jev, with no degraded mode

<!-- summary: Why search embeds records itself and asks Jev at query time, with no degraded mode. -->

## Context

Finding the records that bear on a piece of work takes two kinds of match: literal (the words appear) and
by meaning (the record is about the same thing in other words). The literal half is deterministic and
belongs to the binary. The meaning half needs a model. Records are many, and an agent needs a short,
ranked set it can actually read.

The meaning half used to be qmd's: a separate program in TypeScript, installed with npm, pinned to one
release and run as a subprocess against an index each project had to build with `qmd index` before its
first search. For one pass of one command, openrecord carried an installer step, three commands, nine
configuration keys, an index per checkout that every new worktree rebuilt from scratch, and qmd's way of
cutting a document into pieces, which knows nothing of what a record is. `search` already needed the
network and `OPENROUTER_API_KEY` for Jev, so embedding over the same API with the same key adds no new
requirement.

## Decision

**Two models run at query time, and only at query time**, both inside `search`, both over OpenRouter
with the one key:

- **An embeddings model**, pinned by the binary (`openai/text-embedding-3-small`), for the meaning pass.
  The pass is openrecord's own: it cuts each scoped record by its own structure — its title and
  description, each `##` section, each `### Scenario:` of a spec, never its frontmatter — embeds the
  pieces and the caller's questions, and keeps each record's best piece against any question. The top 10 records are the semantic hits. The
  vectors are cached by model and text in the main checkout's store, shared by every worktree, so an
  unchanged piece is embedded once; there is no indexing step.
- **Jev**, a ranking model, scores every scoped record from its title, description and the context the
  caller gives. Record bodies are never sent to Jev.

**Neither model decides which records govern a piece of work.** The embeddings model finds candidates,
and Jev's score is a ranking input to what gets served, never a verdict. The served set is a union — the
top few by score, everything above a threshold, every literal hit and every semantic hit — so a record a
pass actually hit is never dropped on ranking alone. Everything else is listed as discarded, never gone.
No query-expansion or rerank model runs on top of either. A tool that decided which records govern a
piece of work would need a judgement-making model of its own, and would stop being a tool about a
format.

**The served set is kept small enough to review**, because every served record has to be read and
marked. The numbers come from measuring it: on Shopfront (`evals/fixtures/shop`, 199 records, 180 blind
questions), the target record was among Jev's top 3 in 91% of questions and among the meaning pass's top
5 in 91%, and its Jev score had a median of 0.87. With the first rule — 20 semantic hits and a Jev
threshold of 0.2 — the meaning pass and Jev alone served about 41 records per search; with 10 semantic
hits and a threshold of 0.5 they serve about 16, and the target was missed once in 180 questions. The
literal pass adds to that whatever the caller's terms match, which depends on the terms an agent
chooses and was not measured. The data and the simulation are in `evals/tools/embedbench` (`-full -dump`).

**A served record is judged from its best part, not from the whole record.** Every served record
carries its chunk closest to the query, whole — whatever served it — taken from the vectors the meaning
pass already computed, so it costs no extra request. On Shopfront's 180 questions a reviewer model given
each served record's best chunk found the target 99% of the time, the same as when given every whole
record, at about a quarter of the input tokens (3,542 against 13,181 per question). The chunk's first line
alone dropped to 97% (92% on ambiguous questions), and an excerpt chosen by a second model (DeepSeek)
reached 98% while adding a call, about 2.5 s and a cost to every search. So there is no command that
prints a record and no rule that one must be opened before it is marked: the agent decides from the
part, and reads a record's file directly only when it has to change it or the part is not enough. The
measurement is `evals/tools/reviewbench`, which now runs only the chunk view; the runs that compared the
others are kept in `evals/fixtures/shop/benchmarks/search/`.

**Both are required.** `search` fails outright without the key, or when either request fails. There is
no degraded mode and no partial result; each failure names its fix.

**Every search is stored**, git-ignored and invisible to every other command, so a person can review
what was served and what was discarded.

**The chunking was measured before it was chosen.** A bench (`evals/tools/embedbench`) ranks records by their
best piece and compares ways of cutting them, with the same model and the same queries, on two stores
described in `fixtures/`: openrecord's own rationale and flows as 33 records with 47 queries, and
Shopfront, a hypothetical shop of 199 records with 180 queries written without reading the records, at
three levels from ambiguous to concrete. Record level, recall@3 / MRR:

| Variant | openrecord-docs | Shopfront | Shopfront, ambiguous queries |
| --- | --- | --- | --- |
| Whole record | 0.46 / 0.58 | 0.73 / 0.62 | 0.43 / 0.34 |
| qmd's generic chunking | 0.56 / 0.63 | 0.73 / 0.62 | — |
| By section and scenario | 0.73 / 0.82 | 0.83 / 0.71 | 0.72 / 0.59 |

On Shopfront qmd's chunking is the whole record, since no record exceeds its 3,600-character window.
Cutting by section and scenario won 19 queries and lost 3 against qmd's on openrecord-docs, and won 62 and
lost 31 against the whole record on Shopfront. A line in front of each piece naming the record's kind,
title and section measured no better (0.70 / 0.80 and 0.82 / 0.71), so pieces carry none.

## The scope is the whole store unless narrowed {#whole-store}

`--for` used to be required, and a bare `decisions` was refused, because records were first imagined
grouped by repository: a component would be a separate codebase, and a record would be read in one of
them or not at all. Components turned out to be parts of one project, and a decision filed under a
system-wide component governs the others too. A required scope made the agent guess which components a
question or a piece of work concerned before searching, and a wrong guess hid the record that answered.

So `--for` is optional: without it the scope is every spec and every component's decisions, and a bare
`decisions` is every component's decisions. Searching the whole store keeps the served set small enough
to review, because what is served is bounded by the serving rule, not by the size of the scope: on
MediCore (`evals/fixtures/medicore`, 524 records) a whole-store search served the target record for 98% of the
questions (`evals/fixtures/medicore/benchmarks/search/`, the reviewbench run). `--for` stays, repeatable, to narrow
a search that clearly belongs to some components.

## Literal lookup is `search --literal`, with no command of its own {#no-grep}

There used to be a separate `grep`, the literal pass on its own. In 30 real agent sessions on MediCore
(the sessionbench runs, measured now by the `find-what-governs-medicore` eval case) agents never ran it:
they used `search --literal`, or the shell's own grep over `.openrecord/`. `search --literal` covers
literal lookup — exact wording, one entry per record with the number of matching lines — so `grep` was
removed rather than kept as a second way to do one thing.

## The task, the questions and the terms are three inputs {#questions}

`search` takes three things the caller writes, one for each
pass. `--context` is the task, in one line: Jev scores every record's title and description against it,
so it is one value. `--question` is what the embeddings pass is asked, and it is repeatable: a change
touches several concerns, and one sentence that tries to cover all of them sits between them and is
close to none. Each record is ranked by its best chunk against whichever question fits it, and the semantic
hits stay the top 10 records, so asking more questions never serves more records — it only lets a rule
be found by the angle it is written from. `--literal` is the exact terms, as before.

The flag was `--semantic`, one value. It became `--question`, because what goes in is a question to the
store, not a "semantic" — the word named the mechanism, not what the caller writes. `--semantic` was
removed rather than kept as an alias: the only callers are the shipped skills, changed in the same
release, and a second spelling would be one more thing for an agent to choose between. Searches stored
before the rename still load: their one `semantic` is read as one question.

How to write the three is guidance, not a rule the binary enforces, and it lives in one shipped file,
`deploy/_shared/search.md`, which every skill and subagent that searches reads. The questions are found
by walking the concerns catalogue — one per concern the change touches, in a rule's words — because the
first `impactbench` run on Shopfront, with the task's own text as the only question, served just 60% of
the rules filed under other components: a rule about where secrets live shares no words with "add
Google sign-in". The one exception is comparing a record with the others (reconcile, mine): there the
context is that record whole, which reached recall 0.94 on reconciling.

## Alternatives considered

- **Keep qmd.** Rejected: a second program to install and pin, an index to build before the first search
  and to rebuild in every worktree, and three commands and nine keys, all for one pass that the same
  OpenRouter key can do.
- **Migrate qmd's code into openrecord.** Rejected: that means rewriting a whole search engine — BM25,
  vectors, rerank, local models — in Go, or shipping Node with the binary, and keeping a fork in step
  with its upstream. Search needs one embedding pass, not an engine.
- **qmd's generic chunking, ported as is.** Rejected on the measurements above: a document up to 3,600
  characters is one piece and a longer one is cut in overlapping windows at the best-scoring heading or
  paragraph, which knows nothing of a record's sections or scenarios. On a store of records of ordinary
  length it is the whole record, and it loses most where the query is vaguest.
- **Local embeddings, with no network.** Rejected: a model shipped with or downloaded by the binary, for
  a command that already needs the network for Jev.
- **A degraded mode without the meaning pass or Jev.** Rejected: there is no partial result.
- **A model that decides what governs a change.** Rejected: see
  [a-framework-that-never-decides.md](a-framework-that-never-decides.md).
- **Query expansion or a rerank model on top.** Rejected for the same reason.
- **A required `--for`.** Rejected: see [the scope](#whole-store); the agent had to guess the
  components before it knew where the answer was filed.
- **One embeddings call per question, or the top 10 per question.** Rejected: one call embeds the
  chunks and every question together, and the served set stays bounded by the serving rule however many
  questions are asked ([the three inputs](#questions)).
- **Keeping `--semantic` as an alias of `--question`.** Rejected: see [the three inputs](#questions).

## Consequences

- `search` needs `OPENROUTER_API_KEY` and the network before it works at all; nothing else is installed.
- The first search in a repository embeds its whole scope; later ones only what changed.
- Changing the embeddings model is the binary's decision, and it re-embeds everything once.
- Record text goes to the embeddings endpoint; only titles and descriptions go to Jev.
- No score ever appears in the output; ranking only orders what is served.
- Every other command stays deterministic and works offline.

## Related

- [a-framework-that-never-decides.md](a-framework-that-never-decides.md)
- [Find what governs a change](../flows/find-what-governs-a-change.md)
- [Set up a project](../flows/set-up-a-project.md)
- [`search`](../reference/cli-find.md#search), [`embeddings status`](../reference/cli-find.md#embeddings-status),
  [`jev status`](../reference/cli-find.md#jev-status)
