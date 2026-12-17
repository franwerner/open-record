# ts/bench — benchmarks of openrecord's agent flows

A benchmark is **one file of data**: which flow of the product runs, on which fixture, with which
variants and how many trials, and its cases, each with what should come out. It has no code of its own:
the flows, the grader and the report are shared. promptfoo runs it, every session runs as the lab user
`orlab`, and each run is recorded and compared with the one before.

```
scripts/check.sh bench draft-review                      run it, record it, compare it with the last run
scripts/check.sh bench draft-review --trials 1 --filter '^c0[1-4] ' --no-record   a quick try
scripts/check.sh bench compare draft-review              the last two recorded runs side by side
```

`scripts/check.sh bench` installs `node_modules/` from `package-lock.json` when it is missing or stale
(`npm ci`, npm's cache in `.tools/npm-cache`), runs `tsc --noEmit` and `node --test`, then
`node src/run.ts <args>`. Nothing is installed for the person running it. It needs Node 26 or later
(TypeScript runs without a build step) and the lab user `orlab`, logged in to Claude Code
(`e2e-ai/README.md#one-time-lab-setup`).

`ts/go.mod` makes `ts/` a Go module of its own, so the Go toolchain's `./...` never walks into it: npm
packages under `node_modules/` (promptfoo among them) ship `.go` files.

## How a run goes

```mermaid
flowchart LR
  Y[(benchmark.yaml)] --> R{{run.ts}}
  R --> PF{{promptfoo}}
  PF --> F[flow as orlab]
  F --> G{{grader}}
  G --> REP{{report}}
  REP --> H[(history/)]
```

1. `src/run.ts` reads `benchmarks/<name>/benchmark.yaml` and writes a promptfoo config for it under
   `.runs/<name>/<time>/` (ignored by git): one provider per variant that runs, one test per case, the
   shared assertion.
2. promptfoo runs every case through every variant, `trials` times (`--repeat`), with `--no-cache`. The
   provider (`src/provider.ts`) runs the benchmark's flow, opening each session as `orlab`
   (`src/session.ts`); every trial gets fresh sessions.
3. The grader (`src/grade.ts`) scores each answer against the case's truth; promptfoo's raw results,
   transcripts included, stay in `.runs/`.
4. The report (`src/report.ts`) adds them up; the run is written to `history/` and compared, cell by
   cell, with the run recorded before it.

## The benchmark file

`benchmarks/<name>/benchmark.yaml` (`benchmarks/draft-review/benchmark.yaml` is a full example):

```yaml
description: what the benchmark asks, in one sentence
kind: capability            # capability: a hill to climb; regression: expected near 100%
flow: draft-review          # a flow of src/flows/
stores: {shop: shopfront}   # fixture store → the component whose records are in scope
trials: 2                   # trials per case and variant
variants:
  - {name: filter, title: With filter, options: {scope: folder}}           # runs the flow
  - {name: all, title: No filter, options: {scope: component}}
  - {name: "all, same type", of: all, rescore: same-type}                   # recounts all's answers
report:
  columns: {finds the record: [covers, edit], clashes: [clash]}  # column → relations it counts
  outcomes: [covered, edit, new]                                 # outcomes counted, in order
  outcome_from: [covers, edit]   # an outcome is right only when it rests on an expected record
cases:
  - id: c01
    tags: {store: shop, kind: decision}     # free; --filter matches the id and the tags
    input: {...}                            # what the flow is given: see the flow
    expect:
      outcome: covered
      records:                              # what should come out, with its relation
        decisions/shopfront/domain-logic/checkout/address-validation.md: covers
      ignore: [specs/flow/enter-shipping-address.md]   # doubtful: counts neither way
```

`load` (`src/benchmark.ts`) refuses a file that breaks the format, naming the case and the reason.

## The grader

One grader, code, deterministic (`src/grade.ts`), for every benchmark. Per answer:

- **found**: per report column, how many of the expected records of its relations came out, with any
  relation;
- **missed** and **extra**: expected records that did not come out; records that came out and the truth
  neither expects nor ignores;
- **outcome**: right when it equals the expected one and, if `outcome_from` is given, rests on a record
  the truth expects with one of those relations;
- **pass**: the outcome is right and nothing is missed; **score**: partial credit, the expected records
  found plus the outcome, over how many there are.

The report counts, per variant, every column, every outcome, the extras, and how often a case passes:
per trial, in at least one of k trials (**pass@k**) and in all k (**pass^k**).

A record that came out and that the truth never considered is counted as extra, unjudged. Judging it
needs a model grader with a rubric (see [Alignment](#alignment-with-current-practice)); there is none yet.

## The flows

A flow is the code that turns a case's input into an answer (`src/flows/`); every flow answers with the
records it returned, each with a relation and a reason, and optionally an outcome. A benchmark only names
one.

| Flow | Input | Options | Relations and outcome |
| --- | --- | --- | --- |
| `draft-review` | `store`, `kind` (`decision` or `spec`), `folder`, `draft` (`title`, `description`, `body`) | `scope`: `folder` or `component`; `model` | `covers`, `edit`, `clash`; outcome `covered`, `edit` or `new`. Rescore `same-type` |
| `impact-review` | `files`, `context` | `project`: a project in `orlab`'s home with a built fixture and the binary `e2e-ai/lab/refresh.sh` installed | `governs`, `related`, the groups `impact --for-review` hands records over in |

`draft-review` is the reviewer session task 33 measured (one Sonnet session, no tools, nothing of its
own loaded). `impact-review` runs `openrecord impact --files … --for-review --context …` as the product
runs it today. A new flow is a file in `src/flows/` and a line in `src/flows/index.ts`; when the runtime
of task 55 exists, the provider and `session.ts` change and benchmarks stay as they are.

## promptfoo

Pinned to **0.128.0** in `package.json` and `package-lock.json` (MIT license; checked on 2026-12-16, the
latest release then); `yaml` 2.9.1 (ISC) reads the benchmark files. promptfoo runs as the developer, but
keeps everything of its own inside this folder: `PROMPTFOO_CONFIG_DIR` is `.promptfoo/` (its database and
logs), and telemetry, update checks and sharing are off. `node_modules/.bin/promptfoo view`, with the same
`PROMPTFOO_CONFIG_DIR`, opens its viewer on past runs, with each answer's grade.

## History

A recorded run (`history/<date>.json`, then `<date>-2.json`…) keeps the date, `git describe`, the commit,
whether tracked files had changes, promptfoo's version, the trials, the variants, the report and one
compact line per answer. It is the source of truth for the run's numbers; the raw results and transcripts
stay in `.runs/`. The **fingerprint** hashes what decides the numbers: the benchmark's folder (but
`history/`), its flow, the grader and the fixture records. Two runs compare cleanly only when they share
it; `compare` warns when they do not.

`tools/benchhistory` was not reused: it is Go, records one fixture's `search` measurements under
`fixtures/<name>/benchmarks/`, and its record names a query set and `search`'s serving rule; a benchmark
here may span fixtures and has neither.

## draft-review

Task 33's measurement, as data: 24 drafts of `shop` and `medicore` records, and for each, the records
it repeats, changes or contradicts. How the drafts and the truth were made is in the comment at the top
of `benchmark.yaml`; the votes the truth comes from, and task 33's own answers, are in `provenance/`.
`src/report.test.ts` checks that the shared grader, reading this file, gives task 33's table from those
answers:

| | finds the record | already covered | edit | new | extra | clashes |
| --- | --- | --- | --- | --- | --- | --- |
| With filter (the chosen folder) | 30 of 34 | 12 of 16 | 18 of 18 | 14 of 14 | 1 | 4 of 14 |
| No filter (the whole component) | 34 of 34 | 16 of 16 | 17 of 18 | 9 of 14 | 10 | 7 of 14 |
| No concern filter, same type | 34 of 34 | 16 of 16 | 18 of 18 | 13 of 14 | 4 | 4 of 14 |

## Alignment with current practice

Checked on 2026-12-17 against Anthropic's
[Demystifying evals for AI agents](https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents)
(2026-01-09) and [Inspect AI](https://inspect.aisi.org.uk)'s dataset, solver and scorer.

| Practice | Here |
| --- | --- |
| A task is an input with success criteria; a trial is one attempt; several trials | A case (`input`, `expect`); `trials`; promptfoo's `--repeat` |
| Data apart from the code that runs it (Inspect: dataset, solver, scorer) | `benchmark.yaml`, a flow, the shared grader |
| Each trial starts from a clean environment | Fresh `claude -p` sessions with no history, settings or tools. `impact-review` stores a search in its project each time: a shared state to keep in mind |
| Grade the outcome, not the path | The records and the outcome are graded; the steps are not |
| Partial credit | `score` |
| Read the transcripts | Kept with the raw results in `.runs/`, and in promptfoo's viewer |
| pass@k and pass^k | Both, per variant |
| Capability and regression evals | `kind` |
| Balanced cases: when something should come out and when it should not | draft-review has `new` drafts, where nothing should cover or edit |
| Prefer code graders; model graders with a rubric, one dimension at a time, an "unknown" way out, calibrated against people | Code grader only. **Missing**: a model grader for records the truth never judged |
| Start with 20–50 tasks from real failures | draft-review: 24 written cases. **Missing**: turning failures seen in real sessions into cases |
| Unambiguous tasks, with a reference solution | The truth is four blind votes; doubtful records are left out. `src/grade.test.ts` checks every case passes with its own truth as the answer |
