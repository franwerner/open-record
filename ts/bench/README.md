# ts/bench — benchmarks of openrecord's agent flows

A measurement that can be run again after every change: its cases, its truth and its scoring live here,
promptfoo runs it, every session runs as the lab user `orlab`, and each run is recorded and compared with
the one before.

```
scripts/check.sh bench draft-review                 run it: 2 repetitions, 6 sessions at once
scripts/check.sh bench draft-review --repeat 1 --filter '^c0[1-4] ' --no-record   a quick try
scripts/check.sh bench compare draft-review         the last two recorded runs side by side
```

`scripts/check.sh bench` installs `node_modules/` from `package-lock.json` when it is missing or stale
(`npm ci`, npm's cache in `.tools/npm-cache`), runs `tsc --noEmit` and `node --test`, then
`node src/run.ts <args>`. Nothing is installed for the person running it. It needs Node 26 or later (TypeScript runs
without a build step) and the lab user `orlab` (`e2e-ai/README.md#one-time-lab-setup`).

`ts/go.mod` makes `ts/` a Go module of its own, so the Go toolchain's `./...` never walks into it: npm
packages under `node_modules/` (promptfoo among them) ship `.go` files.

## promptfoo

Pinned to **0.128.0** in `package.json` and `package-lock.json` (MIT license; checked on 2026-12-16, the
latest release then). It runs as the developer, but keeps everything of its own inside this folder:
`PROMPTFOO_CONFIG_DIR` is `.promptfoo/` (its database and logs), and telemetry, update checks and sharing
are off. `node_modules/.bin/promptfoo view`, with the same `PROMPTFOO_CONFIG_DIR`, opens its viewer on past runs.

## How a run goes

```mermaid
flowchart LR
  R{{src/run.ts}} --> PF{{promptfoo eval}}
  PF --> PV[provider: orlab]
  PV --> S[/claude -p sessions/]
  PF --> A{{assert.ts}}
  PF --> RAW[(.runs/ results.json)]
  RAW --> REP{{report.ts}}
  REP --> H[(history/)]
```

1. `src/run.ts` checks `sudo -n -u orlab true`, then runs `promptfoo eval` in the benchmark's folder with
   `--no-cache` and `--repeat`, writing the raw results to `.runs/<benchmark>/<time>/results.json`
   (ignored by git).
2. Each test is run once per provider of the config: a benchmark's variants are its providers.
3. The benchmark's `report.ts` turns the results into its table; the run is written to `history/` and
   compared, cell by cell, with the run recorded before it.

## The provider

`src/provider.ts` is the only promptfoo provider; it launches sessions as they run today, always as
`orlab`:

| `config.mode` | What it runs | The answer |
| --- | --- | --- |
| `claude-session` | The benchmark's protocol (`config.protocol`, relative to the benchmark's folder) talks to `claude -p` sessions the provider opens (`src/session.ts`): no tools, MCP servers, settings or history, in `~/bench-empty` of `orlab`'s home, over stream-json. A turn whose answer is not the JSON asked for is asked again, three turns in all | What the protocol returns, as JSON |
| `impact-review` | `openrecord impact --files <vars.files> --for-review --context <vars.context>` in `config.project`, a project of `orlab`'s home, with the binary `e2e-ai/lab/refresh.sh` installed | The command's JSON |

A protocol only sees `open({system, model})` and `session.ask(text, ok)`. When the runtime of task 55
exists, the provider changes and the cases, protocols and scoring stay.

## A benchmark's folder

`benchmarks/<name>/`:

| File | Holds |
| --- | --- |
| `promptfooconfig.yaml` | Its providers (one per variant), tests and assertion |
| `tests.ts` | The tests, one per case of `data/` |
| `protocol.ts` | What the sessions are asked, for `claude-session` |
| `assert.ts` | promptfoo's pass or fail for one answer, and its counts as named scores |
| `report.ts` | `summarize(results)`: the run's table and the rows two runs are compared on (`src/summary.ts`) |
| `data/` | Cases and truth |
| `history/` | One JSON per recorded run and a `README.md` with a row each |
| `*.test.ts` | Its tests, run by `npm test` |

What is proper to a measurement — its cases, its truth, its rubric — is written by its task; this folder
gives the structure: run, repeat, score, record, compare.

## History

A recorded run (`history/<date>.json`, then `<date>-2.json`…) keeps the date, `git describe`, the commit,
whether tracked files had changes, promptfoo's version, the repetitions, the providers, the summary and
one compact line per answer. It is the source of truth for the run's numbers; the raw results stay in
`.runs/`. The **fingerprint** is a hash of every file of the benchmark's folder but `history/` and its
tests: two runs compare cleanly only when they share it, and `compare` warns when they do not.

`tools/benchhistory` was not reused: it is Go, records one fixture's `search` measurements under
`fixtures/<name>/benchmarks/`, and its record names a query set and `search`'s serving rule; a benchmark
here may span fixtures and has neither.

## draft-review

Task 33's measurement: does the reviewer find the records a draft would repeat, change or contradict? 24
drafts of `shop` and `medicore` (12 to choose the folder for, 12 to confirm), one Sonnet session per draft
and variant: `filter` reads only the folder the draft is filed in, `all` the whole component; a scope over
120,000 characters is first cut by title. The truth is four blind votes per record — two from
`data/gold.json`, two from `data/judge.json` — and a relation counts when three agree. A third row
recounts the `all` answers keeping a covers or edit relation only on a record of the draft's own type.
`data/answers-33.json` holds task 33's own answers, and `score.test.ts` checks the scoring reproduces its
table from them:

| | finds the record | already covered | edit | new | extra | clashes |
| --- | --- | --- | --- | --- | --- | --- |
| With filter (the chosen folder) | 30 of 34 | 12 of 16 | 18 of 18 | 14 of 14 | 1 | 4 of 14 |
| No filter (the whole component) | 34 of 34 | 16 of 16 | 17 of 18 | 9 of 14 | 10 | 7 of 14 |
| No concern filter, same type | 34 of 34 | 16 of 16 | 18 of 18 | 13 of 14 | 4 | 4 of 14 |

A new run's "extra" can only grow: a record no earlier reviewer returned was never judged, so it counts as
extra unless gold names it.
