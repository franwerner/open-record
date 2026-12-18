# Fixtures

A fixture is a project described only by openrecord records, kept here as sources so it can be rebuilt
anywhere: in a scratch directory for a measurement, or in the lab user's home for a real agent session.
Its records are never written by hand into a store: `evals/harness/fixture.py` writes them through
openrecord's own commands, so every record is validated and hash-stamped exactly as for any user, and
the result is laid out like any project that uses openrecord.

| Fixture | Project | Records | Used by |
| --- | --- | --- | --- |
| `openrecord-docs` | openrecord itself: `docs/rationale/` as decisions, `docs/flows/` split into specs | 33 | `evals/tools/embedbench` (its 47 labelled queries) |
| `shop` | Shopfront, a hypothetical e-commerce platform ([README](shop/README.md)) | 199 | measurements on a store of realistic size; later, code generated from its records |
| `medicore` | MediCore, a hospital platform whose store a real onboarding session produced ([README](medicore/README.md)) | 524 | measurements on a large store written the way a user writes one |
| `impact-chain` | A chain of decisions resting on one another, one pending ([README](impact-chain/README.md)) | 5 | `cases/conversational/impact-of-replacing-a-decision.yaml` |
| `upload-crossing` | An upload across an API and a web component, with code files ([README](upload-crossing/README.md)) | 5 | `cases/conversational/impact-of-changing-files.yaml` |
| `gateway-rate-limit` | One decision: rate limiting at the gateway ([README](gateway-rate-limit/README.md)) | 1 | `cases/conversational/define-a-conflicting-decision.yaml` |
| `api-only` | One component and no records ([README](api-only/README.md)) | 0 | `cases/conversational/define-a-decision.yaml`, `split-a-decision-from-its-specs.yaml`, `record-an-architecture-decision.yaml` |
| `upload-flow` | An upload flow spec and the API code implementing it ([README](upload-flow/README.md)) | 1 | `cases/conversational/mine-decisions-from-code.yaml`, `record-a-performance-target.yaml` |
| `upload-body` | The same upload before presigned URLs: its API reads the whole body; an unrelated decision ([README](upload-body/README.md)) | 2 | `cases/conversational/capture-what-a-change-settled.yaml` |
| `upload-actors` | Web and API components and two declared actors, no records ([README](upload-actors/README.md)) | 0 | `cases/conversational/record-actors-in-a-flow.yaml` |
| `file-sharing` | Web and API components only, and the developer who knows the app (`people/developer.md`) ([README](file-sharing/README.md)) | 0 | `cases/conversational/set-up-a-project-by-interview.yaml` |
| `postgres-pgx` | Postgres, and pgx depending on it ([README](postgres-pgx/README.md)) | 2 | `cases/conversational/change-a-decision-others-depend-on.yaml` |
| `order-lifecycle` | One lifecycle spec of an order ([README](order-lifecycle/README.md)) | 1 | `cases/conversational/spec-anchors.yaml` |
| `arch-linter` | A layering decision and the go-arch-lint decision enforcing it, its configuration file ([README](arch-linter/README.md)) | 2 | `cases/conversational/register-a-check.yaml` |
| `upload-load-test` | An upload flow, a quality spec qualifying it, and a local load test's files ([README](upload-load-test/README.md)) | 2 | `cases/conversational/register-a-load-test-sandbox.yaml` |
| `upload-unannotated-test` | An upload flow spec, its code and a test of its too-large scenario with no annotation ([README](upload-unannotated-test/README.md)) | 1 | `cases/worker/annotate-a-test.yaml` |
| `no-println` | A no-fmt.Println decision, two checks enforcing it with their scripts, and code breaking it ([README](no-println/README.md)) | 1 | `cases/worker/make-an-edit-pass-the-checks.yaml` |
| `roadmap-waves` | Six records whose relations order the roadmap in three waves, one pending decision blocking a spec ([README](roadmap-waves/README.md)) | 6 | `cases/orchestrator/open-the-next-run-from-the-roadmap.yaml` |
| `upload-no-storage` | An upload spec that needs files stored and no record saying where, and a handler storing nothing ([README](upload-no-storage/README.md)) | 1 | `cases/worker/stop-on-a-gap-while-implementing.yaml` |
| `no-println-json-errors` | A no-fmt.Println decision enforced by a check, a JSON-errors decision, and code breaking the first ([README](no-println-json-errors/README.md)) | 2 | `cases/worker/implement-through-one-run.yaml`, `compliance-written-by-closing-tasks.yaml` |
| `two-decisions-two-checks` | Two decisions, a check enforcing each, and code breaking the second ([README](two-decisions-two-checks/README.md)) | 2 | `cases/orchestrator/pick-up-a-run-in-progress.yaml` |
| `export-decisions` | An accepted and a pending export decision, and an export job with no retry policy ([README](export-decisions/README.md)) | 2 | `cases/worker/resolve-the-gaps-of-a-run.yaml` |
| `wrapped-errors` | A decision that handler errors are wrapped with `%w`, and code satisfying it ([README](wrapped-errors/README.md)) | 1 | `cases/worker/audit-a-change-through-a-run.yaml` |
| `payments-design` | A modular monolith's payments and orders rules, cross-cutting rules, and a partial refund flow with no code ([README](payments-design/README.md)) | 9 | `cases/worker/design-a-task-with-the-reviewer.yaml` |

## Building one

```bash
evals/harness/fixture.py list
MISE_GO_VERSION=1.26.11 evals/harness/fixture.py build shop --into /tmp/shop
MISE_GO_VERSION=1.26.11 evals/harness/fixture.py check shop     # while writing records
```

`build` creates the directory (it must not exist, or be empty), runs `git init`, copies the fixture's
`files/` tree into it as is, file modes kept (an executable script stays one), creates every
component's directory with a `.keep` file, then runs `component add`, `actor add`, `level add` and
`record write` for every record, `check add` for every check `project.json` lists, and `validate`. The result is `<dir>/.git`, `<dir>/.openrecord/` and
the component directories, so every command works from inside it (`openrecord map`, `search`,
`impact`, `run start`…). It prints a `FAIL` line per record the binary refused, with its findings, a
`WARN` line per warning, and a summary; it exits non-zero on any failure, any `TODO` body, or a store
that does not validate.

`check` does the same in a temporary directory it removes afterwards, and gives every body that is
still `TODO` a valid placeholder, so the records already written can be validated while the others are
not.

Without `--openrecord <binary>`, the binary is built from this checkout; with it, the given binary is
used. The lab user cannot read this repository, so a fixture for a lab session is built by the developer
and copied into the lab user's home, where it keeps working as a project of its own:

```bash
dir=$(mktemp -d) && chmod 755 "$dir"
MISE_GO_VERSION=1.26.11 evals/harness/fixture.py build shop --into "$dir/shop"
sudo -n -u orlab cp -r "$dir/shop" /home/orlab/shop
```

Every command runs with `CLAUDE_CONFIG_DIR` pointed at a temporary directory: building a fixture never
writes Claude Code configuration (see `CLAUDE.md`).

## Importing a store

`evals/harness/fixture.py import <dir>/.openrecord --name <name>` turns an existing store into a new fixture: a
`project.json` with its components (every path), actors (with their aliases) and the title and
description of every level, and one source per record. It refuses a name whose `records/` already exists.
Building the imported fixture writes the same files back: compare the built `.openrecord/` with the
original to prove it.

## The format

```
evals/fixtures/<name>/
  project.json          {"name", "components": [{"id", "path" or "paths", "title", "description"}],
                         "actors": [{"id", "kind", "description", "aliases"?}],
                         "levels"?: [{"coordinate", "title", "description"}],
                         "checks"?: [{"id", "command", "justified-by", "enforces"?, "config"?, "needs"?}]}
  records/<store path>  one source per record; a project with no records has no records/
  files/<project path>  files copied into the built project as they are, modes kept: code, tests, scripts
  queries/<store path>.json   labelled questions about one record (optional)
  tasks/<id>.json       labelled code changes and the records that govern them (optional)
  benchmarks/<flow>/    one report per recorded measurement run, and a README.md table of them
  README.md             what the project is, and what its records must agree on
```

A source is `key: value` header lines, a line that is only `---`, and the record's body:

```
title: Adding to cart reserves nothing
description: Stock is not reserved when an item is added to a cart; it is reserved only when checkout starts.
serves: specs/flow/add-to-cart.md
depends-on: decisions/inventory/domain-logic/reservations-expire.md
---
## Context
...
```

The keys are the flags of `record write`: `title`, `description`, `status` (default `accepted`),
`components`, `initiated-by`, `qualifies`, `serves` and `depends-on`, the last five space-separated.
Levels are created from the records' directories, parents first; a level listed in `project.json`'s
`levels` gets its title and description from there, any other its default. Records are written functional
specs first, then quality specs, then decisions, each after the decisions it depends on, so every
relation names a record that already exists.

## Files

`files/` holds the project's own files, laid out as they are in the built project: `files/src/api/upload.go`
becomes `<dir>/src/api/upload.go`. They are copied before the store is written, so an `@record:` annotation in
them is there when `validate` runs. `evals/fixtures/go.mod` makes `evals/fixtures/` a Go module of its own, so
the Go code in a fixture's `files/` is never built, vetted or linted as this repository's code.

## Checks

`project.json`'s `checks` are the project's `checks.json`, declared with `check add` after every record is
written (each names the decision that justifies it): `enforces` and `config` are lists, one flag per member.
The scripts they run go in `files/`, executable. `no-println` is the example.

## Queries

A fixture can carry questions to measure how well a record is found: `queries/<store path>.json`, one
file per record evaluated, named after it. They are never copied into a built project — an agent working
in it must not be able to read the answers — so whoever runs a measurement reads them from here.

```json
{
  "target": "decisions/payments/runtime/idempotency-keys-to-provider.md",
  "also": ["specs/process/retry-failed-captures.md"],
  "situation": "What happens, to whom, in plain words, without the record's vocabulary.",
  "queries": [
    { "level": "ambiguous", "prompt": "..." },
    { "level": "medium", "prompt": "..." },
    { "level": "concrete", "prompt": "..." }
  ]
}
```

- `target` is the record the question must find; `also` lists other records a careful reviewer would
  accept as governing the same work, so finding them is never counted as a miss.
- `prompt` is the task as a person or an agent would put it, and the only thing a search or an agent is
  given. It never names the record:

  | Level | Describes | Never contains |
  | --- | --- | --- |
  | `ambiguous` | a symptom or a goal in a user's words; it could point at several records | the record's domain terms, the component's name |
  | `medium` | the area and the problem | the mechanism, the concrete values |
  | `concrete` | the specific behaviour or value, paraphrased | the title's words, phrases copied from the record |

- The prompts are written blind, in two steps, so nobody who has read the record's text writes them: an
  agent that reads the record writes `situation`, a circumstance in which someone would need it, in
  everyday words; a second agent that never opens `records/` writes the three prompts from `situation`
  alone.
- `evals/harness/fixture.py check <name>` also checks every query file: the target and `also` records exist,
  the file is named after its target, the three levels are there, and no prompt shares a content word
  with the target's title, repeats a run of three words (two of them content words) from the record, or
  names the component at the `ambiguous` and `medium` levels.
- `evals/tools/embedbench -queries evals/fixtures/<name>/queries` runs them and reports each measure by level;
  `cases/conversational/find-what-governs-<name>.yaml` gives a real agent their prompts and grades the records
  it names (`evals/README.md#find-what-governs`).

`shop` carries queries for 60 of its records, sampled by module and record type (30 decisions, 12
flows, 8 processes, 4 quality, 3 rule and 3 lifecycle specs); more are added in later rounds. `medicore`
carries 60 with the same mix, sampled across its components.

Both fixtures were rearranged by real boundaries on 2026-12-15, which changed the paths in `queries/` and
`tasks/` and so their fingerprints: runs recorded before do not compare with later ones.

## Tasks

A fixture can carry code changes to measure how well what governs a change is found from the files it
touches:
`tasks/<id>.json`, one file per change. Like queries, they are never copied into a built project.

```json
{
  "files": ["src/payments/refunds/issue.go"],
  "governs": ["decisions/payments/runtime/idempotency-keys-to-provider.md", "decisions/platform/..."],
  "also": ["specs/process/retry-failed-captures.md"],
  "situation": "What change is wanted, by whom, in plain words, without the records' vocabulary.",
  "task": "The change as a person would ask for it."
}
```

- `files` are the code files the change touches, under the components' paths; they need not exist.
- `governs` is every record the change must keep; `also`, records a careful reviewer would accept as
  relevant, never counted as a miss or as noise. Which of `governs` are filed under a component that
  owns none of `files` — what `impact` alone cannot reach — is computed from `project.json`, never
  written down.
- Written blind, as queries are: an agent that reads the records chooses the change, labels it and
  writes `situation`; a second agent that never opens `records/` writes `task` from `situation` and
  `files` alone.
- `evals/harness/fixture.py check <name>` also checks every task file: each file sits under a component's
  path, every `governs` and `also` record exists and is in one list only, and neither `situation` nor
  `task` repeats a run of three words (two of them content words) from a governing record.

`shop` carries 20 tasks across its modules, all governed only by records in `impact`'s reach: it is one
component. `medicore` carries 12 (scopes of up to 511 records), two of them governed by a record filed outside
their files' components; both steps were
written by agents on 2026-12-15, not by a person.

## Benchmarks

`benchmarks/` keeps the history of what was measured on the fixture, one folder per flow measured, each
with one file per recorded run and a `README.md` with one row per run:

| Folder | Flow | Tools |
| --- | --- | --- |
| `search/` | Finding records with `search`: chunking, serving, review, real sessions | `evals/tools/embedbench`, `evals/tools/reviewbench`; sessionbench, retired: its measure is the `find-what-governs-<name>` cases, recorded in the results database (`evals/README.md#results`) |
| `impact/` | Finding what governs a code change from its files: `impact --files` ranked against a task, a mode removed on 2026-12-15, beside a `search` over the whole store. Kept as history | `tools/impactbench`, removed with it |

A flow gets its own folder because runs of different flows never compare; a folder is per flow, not per
command, since one flow may run several commands. Each tool writes both with
`-record evals/fixtures/<name>/benchmarks/<flow>`: a `<date>-<tool>.json` holding the run's version, query set
fingerprint, serving rule, models, cost, aggregate numbers and compact per-query results, which is the
source of truth for its numbers (`evals/tools/embedbench/README.md#recording-a-run`). Runs recorded before
`-record` are markdown reports opening with the same facts. Two runs compare only when they share the
query set fingerprint (a hash of the `queries/` files, or of `tasks/` for `impact/`) and the serving rule.
Raw dumps (`-dump`, `-raw`), caches and record texts are never kept here: they are large and rebuilt by
running the tool again.

## Adding a fixture

Create `evals/fixtures/<name>/project.json` and its `records/`, write each source with a `TODO` body first if
the outline comes before the prose, and run `evals/harness/fixture.py check <name>` until it reports no
`FAIL`. A lifecycle always keeps two warnings, `unreachable-state` on its first state and
`dead-end-state` on each terminal one: `validate` has no notion of start or end states, and they are
never silenced by inventing transitions.
