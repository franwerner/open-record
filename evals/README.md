# evals — openrecord measured as a product, with AI agents

An eval runs openrecord the way it is used, by a real agent, as the lab user `orlab`, and checks what came
out against a truth: the records it found or wrote, the outcome it reached. Every run is graded, recorded and
compared with the one before.

`evals/` measures **the product**. Checks of this repository's own code — formatting, linters, architecture,
docs — are not evals: they are tests next to the code and tools in `tools/`, run by `scripts/check.sh fast`.
`e2e/` drives the binary with no AI.

```
scripts/check.sh eval draft-review                      run it, record it, compare it with the last run
scripts/check.sh eval draft-review --trials 1 --filter '^c0[1-4] ' --no-record   a quick try
scripts/check.sh eval compare draft-review              the last two recorded runs side by side
```

`scripts/check.sh eval` installs `node_modules/` from `package-lock.json` when it is missing or stale (`npm ci`,
npm's cache in `.tools/npm-cache`), runs `tsc --noEmit` and `node --test`, then `node harness/run.ts <args>`
from the caller's directory. Nothing is installed for the person running it. It needs Node 26 or later
(TypeScript runs with no build step) and the lab user `orlab`, logged in to Claude Code
([The lab](#the-lab)). Its only dependencies are `typescript`, `@types/node` and `yaml` (ISC).

## Layout

```
evals/
  cases/<role>/<case>.yaml   one file of data per case, grouped by the role it tests
  fixtures/<name>/           projects described by records (README.md): the start of a case, and its truth
  provenance/<case>/         the evidence a case's truth came from
  history/<role>/<case>/     every recorded run: one JSON each and a README.md with a row each
  lab/                       setup.sh and refresh.sh of the lab user orlab
  harness/                   the only code: the runner, flows, grader, report, history; fixture.py builds a fixture
  .runs/                     raw results and transcripts of each run (ignored by git)
```

Scenarios in `e2e-ai/scenarios/` are older evals in another format; they move here, case by case.

## How a run goes

```mermaid
flowchart LR
  Y[(case file)] --> R{{run.ts}}
  R --> T[trials, several at once]
  T --> F[flow as orlab]
  F --> G{{grader}}
  G --> REP{{report}}
  REP --> H[(history/)]
```

1. `harness/run.ts` reads the case file and checks it (`harness/benchmark.ts`), and lists the trials: every
   case through every variant that runs, `trials` times (`harness/trial.ts`).
2. It runs them, `--concurrency` at a time (6 by default). Each trial runs the case's flow
   (`harness/flows/`), which opens its sessions as `orlab` (`harness/session.ts`); every trial gets fresh
   sessions, and a trial that fails keeps its error without stopping the run.
3. The raw results, with every session's transcript, go to `.runs/<role>/<case>/<time>/trials.json`.
4. The grader (`harness/grade.ts`) scores each answer against the case's truth, and the report
   (`harness/report.ts`) adds them up. The run is written to `history/` and compared, cell by cell, with the
   run recorded before it. `--from trials.json` grades a run again without running it.

## The case file

`cases/<role>/<case>.yaml` (`cases/conversational/draft-review.yaml` is a full example). A case is named by
its file name, or by `<role>/<case>` when two folders hold the same name:

```yaml
description: what the case asks, in one sentence
kind: capability            # capability: a hill to climb; regression: expected near 100%
flow: draft-review          # a flow of harness/flows/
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

`load` (`harness/benchmark.ts`) refuses a file that breaks the format, naming the case and the reason.

## The grader

One grader, code, deterministic (`harness/grade.ts`), for every case file. Per answer:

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

A flow is the code that turns a case's input into an answer (`harness/flows/`); every flow answers with the
records it returned, each with a relation and a reason, and optionally an outcome. A case file only names
one.

| Flow | Input | Options | Relations and outcome |
| --- | --- | --- | --- |
| `draft-review` | `store`, `kind` (`decision` or `spec`), `folder`, `draft` (`title`, `description`, `body`) | `scope`: `folder` or `component`; `model` | `covers`, `edit`, `clash`; outcome `covered`, `edit` or `new`. Rescore `same-type` |
| `impact-review` | `files`, `context` | `project`: a project in `orlab`'s home with a built fixture and the binary `evals/lab/refresh.sh` installed | `governs`, `related`, the groups `impact --for-review` hands records over in |

`draft-review` is the reviewer session task 33 measured (one Sonnet session, no tools, nothing of its
own loaded). `impact-review` runs `openrecord impact --files … --for-review --context …` as the product
runs it today. A new flow is a file in `harness/flows/` and a line in `harness/flows/index.ts`; when the
runtime of task 55 exists, `session.ts` changes and the case files stay as they are.

## History

A recorded run (`history/<role>/<case>/<date>.json`, then `<date>-2.json`…) keeps the date, `git describe`,
the commit, whether tracked files had changes, the trials, the variants, the report and one compact line per
answer. It is the source of truth for the run's numbers; the raw results and transcripts stay in `.runs/`.
The **fingerprint** hashes what decides the numbers: the case file, its `provenance/`, its flow, the grader
and the fixture records. Two runs compare cleanly only when they share it; `compare` warns when they do not.
Runs recorded before `evals/` existed ran under promptfoo (their `promptfoo` field) and hashed other paths,
so a comparison with them warns.

`evals/fixtures/<name>/benchmarks/` keeps the older measurements of `tools/embedbench`, `reviewbench` and
`sessionbench` (`tools/benchhistory`), which still have to move here.

## draft-review

Task 33's measurement, as data: 24 drafts of `shop` and `medicore` records, and for each, the records
it repeats, changes or contradicts. How the drafts and the truth were made is in the comment at the top
of its file; the votes the truth comes from, and task 33's own answers, are in `provenance/draft-review/`.
`harness/report.test.ts` checks that the shared grader, reading this file, gives task 33's table from those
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
| A task is an input with success criteria; a trial is one attempt; several trials | A case (`input`, `expect`); `trials` |
| Data apart from the code that runs it (Inspect: dataset, solver, scorer) | The case file, a flow, the shared grader |
| Each trial starts from a clean environment | Fresh `claude -p` sessions with no history, settings or tools. `impact-review` stores a search in its project each time: a shared state to keep in mind |
| Grade the outcome, not the path | The records and the outcome are graded; the steps are not |
| Partial credit | `score` |
| Read the transcripts | Kept with the raw results in `.runs/` |
| pass@k and pass^k | Both, per variant |
| Capability and regression evals | `kind` |
| Balanced cases: when something should come out and when it should not | draft-review has `new` drafts, where nothing should cover or edit |
| Prefer code graders; model graders with a rubric, one dimension at a time, an "unknown" way out, calibrated against people | Code grader only. **Missing**: a model grader for records the truth never judged |
| Start with 20–50 tasks from real failures | draft-review: 24 written cases. **Missing**: turning failures seen in real sessions into cases |
| Unambiguous tasks, with a reference solution | The truth is four blind votes; doubtful records are left out. `harness/grade.test.ts` checks every case passes with its own truth as the answer |

## The lab

Every session an eval opens runs as `orlab`, a lab user with its own home and its own Claude Code login, so
openrecord is never installed or configured for the person developing it. Once:

```
sudo bash evals/lab/setup.sh
sudo -iu orlab claude      # then /login
```

When the login expires (a trial fails with "OAuth session expired"), log in again the same way.
`evals/lab/refresh.sh` rebuilds openrecord from this checkout and installs it for `orlab` only; flows that run
the binary, such as `impact-review`, need it.
