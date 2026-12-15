# Store layout

<!-- summary: The `.openrecord/` directory: what lives where, and the format of every file the binary writes. -->

The `.openrecord/` directory: what lives where, and the format of every file the binary writes. Which
checkout each part is read from: [README.md#the-repository](README.md#the-repository).

## The tree {#tree}

```
.openrecord/
├── decisions/
│   └── <component>/                 one folder per component declared in components.json
│       ├── INDEX.md
│       └── <concern>/               structure, runtime, data, security…
│           ├── INDEX.md
│           ├── <record>.md
│           └── [<subgroup>/]        one level, never nested
│               ├── INDEX.md
│               └── <record>.md
├── specs/
│   └── <type>/                      flow | rule | lifecycle | process | quality
│       ├── INDEX.md
│       ├── <capability>.md
│       └── [<subgroup>/]            one level, never nested
├── components.json                  declared surfaces (created by the first `component add`)
├── actors.json                      actors; optional until something needs one
├── checks.json                      the checks registry; optional
├── sandbox.json                     the sandbox registry; optional
├── workspace.json                   commands that prepare a run's worktree; optional
├── compliance/                      one file per record with compliance events
├── .gitignore                       written by the binary; holds `/.env`
├── .env                             project environment for search's models — ignored by git
├── .embeddings/                     search's vector cache — ignored by git
├── .searches/                       stored searches — ignored by git
├── .grants/                         records handed out per Claude session — ignored by git
└── runs/                            runs — ignored by git
```

- Record paths: [record-decision.md#where-it-lives](record-decision.md#where-it-lives) and
  [record-spec.md#where-it-lives](record-spec.md#where-it-lives).
- A folder nested below the allowed depth is reported `unexpected-nesting` and not read.
- `runs/`, `.searches/`, `.grants/` and `.embeddings/` each carry their own `.gitignore`, written the
  first time the directory is created. `.openrecord/.gitignore` gains a `/.env` line the first time any
  command runs against a store whose `components.json` exists. None of these five ever shows in `git status`; every
  other file under `.openrecord/` does.

## `INDEX.md` {#index-md}

Every folder under `decisions/` and `specs/` (component, concern, spec type, subgroup) has one.

```yaml
---
title: Security
description: How the API authenticates callers and limits abuse. Descend here if you touch auth or rate limits.
---
```

- Frontmatter holds exactly `title` and `description`. A missing one is `index-missing-description`;
  any other field is `invalid-frontmatter`.
- No body. A body is `index-has-body`.
- Written by [`component add`](cli-store.md#component-add), [`component edit`](cli-store.md#component-edit)
  and [`level add`](cli-store.md#level-add), never by hand.

## Store format version {#format}

Every JSON file the binary writes carries `"version": "1"`, the store format. A file declaring a format
the build does not understand is `store-format-unknown`. [`version`](cli-store.md#version) reports the
format a build understands as `store_format`.

## Integrity `hash` {#hash}

Every JSON file the binary writes inside `.openrecord/` (`components.json`, `actors.json`,
`checks.json`, `sandbox.json`, `workspace.json`, compliance files, and every file under `runs/`)
carries a `hash` field, always the last key.

**Formula:**

1. Take the value about to be written, with `hash` cleared (the field is `omitempty`, so it is absent).
2. Serialize it with `json.MarshalIndent(value, "", "  ")`.
3. Append one trailing newline.
4. `hash` is the SHA-256 of those bytes, hex-encoded.

The binary then sets `hash` and serializes again, so `hash` lands as the last key.

**Verification:** parse the file, clear `hash`, recompute the digest, and also require the file to be
byte-for-byte what serializing the parsed value produces. An unknown key, a reordered key or
reformatted whitespace fails the second step.

| Code | Severity | What it catches |
| --- | --- | --- |
| `json-hash-missing` | error | The file has no `hash` field. |
| `json-hash-mismatch` | error | The hash does not match the content, or the file is not byte-for-byte what the binary writes. |

- [`validate`](cli-store.md#validate) reports both for every versioned JSON file. Files under `runs/`
  are not walked by `validate`; the `run` commands check their hash when they read them.
- A writer refuses, file untouched, on either code. Read-only commands (`map`, `search`,
  `diagram`, ...) keep working.
- Records use the same idea under `body-hash`:
  [record-decision.md#body-hash](record-decision.md#body-hash).

Why: [`../rationale/integrity-hashes.md`](../rationale/integrity-hashes.md).

## `components.json` {#components-json}

```json
{
  "version": "1",
  "components": [
    { "id": "api", "paths": ["src/api"] },
    { "id": "root", "paths": ["."] }
  ],
  "hash": "3f9a2c..."
}
```

- `paths` are repository-relative directories, not globs. A path covers that directory and everything
  under it. At least one per component (`component-without-paths` otherwise).
- Ownership of a file: the component with the **longest matching path prefix**.
- A component's title and description live in `decisions/<id>/INDEX.md`, not here.
- Findings: `component-duplicate`, `component-without-paths`, `component-path-missing` (warning: a
  declared directory does not exist), `components-undeclared` (something needs the file and it does not
  exist), `components-unreadable`.

Written by [`component add`/`edit`/`remove`](cli-store.md#component).

## `actors.json` {#actors-json}

```json
{
  "version": "1",
  "actors": [
    { "id": "administrator", "kind": "human", "description": "Manages users and content.", "aliases": ["admin"] },
    { "id": "payment-provider", "kind": "external-system", "description": "Notifies payment results." }
  ],
  "hash": "..."
}
```

- `kind`: `human`, `external-system` or `time`.
- `aliases` is optional.

Written by [`actor add`/`edit`/`remove`](cli-store.md#actor).

## `checks.json` {#checks-json}

```json
{
  "version": "1",
  "checks": [
    {
      "id": "arch-layers",
      "command": "go-arch-lint check",
      "justified-by": "decisions/api/delivery/go-arch-lint.md",
      "enforces": ["decisions/api/structure"],
      "config": [".go-arch-lint.yml"]
    },
    {
      "id": "e2e-api",
      "command": "go test ./e2e/...",
      "justified-by": "decisions/api/delivery/testing-strategy.md",
      "needs": "api"
    }
  ],
  "hash": "..."
}
```

- `justified-by`: one decision path. Required.
- `enforces`: record paths or group coordinates. Optional; a check with none is a hygiene check.
- `config`: repository-relative files the tool reads. Optional.
- `needs`: one sandbox id from `sandbox.json`. Optional.
- A `command` containing the literal `{files}` runs over the touched files; one without it runs over the
  whole project.

Written by [`check add`/`remove`](cli-verify.md#check).

## `sandbox.json` {#sandbox-json}

```json
{
  "version": "1",
  "sandboxes": [
    {
      "id": "api",
      "description": "API with its database, to run the e2e suite and watch it work.",
      "components": ["api"],
      "setup": ["docker compose up -d"],
      "ready": { "http": "http://localhost:8080/health", "timeout": 60 },
      "exercise": ["./scripts/smoke-api.sh"],
      "approximates": ["specs/quality/upload-speed.md#upload-speed"],
      "observes": ["decisions/api/uploads/size-limit.md"],
      "logs": { "source": "docker compose logs api", "format": "json" },
      "stop": "docker compose down -v"
    }
  ],
  "hash": "..."
}
```

| Field | Shape | Required |
| --- | --- | --- |
| `id` | string | yes |
| `description` | string | yes |
| `components` | list of declared component ids | no |
| `setup` | list of commands | at least one of `setup`/`start` |
| `start` | one command | at least one of `setup`/`start` |
| `ready.http` / `ready.log` | a URL / a line to wait for | exactly one |
| `ready.timeout` | positive whole number of seconds; written as `60` when not given | always written |
| `exercise` | list of commands | no |
| `approximates` | `specs/quality/<name>.md#<anchor>` list | no |
| `observes` | decision paths | no |
| `logs.source` | command | yes |
| `logs.format` | `json` or `text`; written as `text` when not given | always written |
| `stop` | command | yes |

Written by [`sandbox add`/`edit`/`remove`](cli-verify.md#sandbox).

## `workspace.json` {#workspace-json}

```json
{ "version": "1", "prepare": ["npm ci", "go generate ./..."], "hash": "..." }
```

`prepare` is the ordered list of shell commands [`run start`](cli-run.md#run-start) runs inside a new
worktree. Findings: `workspace-unreadable`, `workspace-command-empty`, `workspace-command-duplicate`.
Written by [`workspace prepare add`/`remove`](cli-run.md#workspace).

## `compliance/` {#compliance-files}

```
.openrecord/compliance/
  specs/flow/upload-file.json
  decisions/api/data/presigned-uploads.json
```

One file per record, at the record's store-relative path with `.md` replaced by `.json`. Written only by
the binary ([`run task done`](cli-run.md#run-task-done) and [`run gap add --blocks`](cli-run.md#run-gap-add)),
in the run's worktree. Versioned.

```json
{
  "version": "1",
  "events": [
    { "event": "adopted", "body-hash": "50d858e0...", "date": "2026-09-10", "verified-with": ["audit"] },
    { "event": "blocked", "body-hash": "9a8b7c6d...", "date": "2026-10-01",
      "blocked-by": [ { "kind": "pending", "record": "decisions/api/uploads/virus-scan.md" } ] },
    { "event": "implemented", "body-hash": "9a8b7c6d...", "date": "2026-10-04", "verified-with": ["checks", "scenarios"] }
  ],
  "hash": "..."
}
```

`events` is the whole history, oldest first. Every event carries `body-hash` (the record's body-hash
when logged) and `date` (`YYYY-MM-DD`), both filled by the binary.

| Event | Means | Extra field |
| --- | --- | --- |
| `implemented` | Code was written or changed to satisfy the record, and verification passed. | `verified-with` |
| `adopted` | No compliance existed; the code already satisfied the record, with no code change. | `verified-with` |
| `verified` | Re-checked with no code change, and still holds. | `verified-with` |
| `blocked` | Work stopped on a gap or a contradiction. | `blocked-by` |

**`verified-with`**: a non-empty list of distinct values from `checks`, `scenarios`, `sandbox`,
`audit`, or `none` alone.

**`blocked-by`**: a non-empty list of entries:

| `kind` | Means | `record` | `note` |
| --- | --- | --- | --- |
| `pending` | Blocked on a record that exists but is not accepted. | required, must exist | optional |
| `contradicts` | An existing record says something incompatible. | required, must exist | optional |
| `missing` | Blocked on a decision nobody has written. | forbidden | required |

There is no stored state, `reason`, author or commit field. The state is computed by
[`compliance status`](cli-verify.md#compliance-status).

| Code | What it catches |
| --- | --- |
| `compliance-unreadable` | The file cannot be parsed, or declares an unknown format. |
| `compliance-event-invalid` | `event` is not one of the four. |
| `compliance-verified-with-missing` | A fulfilled event has no `verified-with`. |
| `compliance-verified-with-invalid` | A value outside the set, a repeat, or `none` with another value. |
| `compliance-blocked-by-missing` | A `blocked` event with no entries. |
| `compliance-blocked-by-kind-invalid` | A `kind` outside the three. |
| `compliance-blocked-by-record-missing` | `record` absent on `pending`/`contradicts`, or present on `missing`. |
| `compliance-blocked-by-note-missing` | A `missing` entry with no `note`. |
| `compliance-blocked-by-not-found` | `record` names a record that does not exist. |
| `compliance-orphan` (warning) | The file's record no longer exists. |

Why: [`../rationale/compliance-is-computed.md`](../rationale/compliance-is-computed.md).

## `runs/` {#runs}

Lives in the main checkout only. Ignored by git through its own `.gitignore`. Nothing under it is
deleted automatically.

```
.openrecord/runs/
  20261006T143012Z-a3f9c1/          one run; id = UTC timestamp + random suffix
    run.json                        id, scope, reason, worktree, branch, commit, state, created, ended
    plan.json                       the plan `run start` computed, once
    tasks.json                      task definitions, plus the history of earlier lists
    tasks/<task-id>.json            one task's execution: state, start snapshot, done results
    gaps/<gap-id>.json              one gap
    sessions/<session-id>.json      the photo of a Claude Code session that used this run
  .pending/<session-id>.json        a session photo not yet taken by a run
```

Every file carries `version` and `hash`. A `run` command that reads a file whose hash is missing or does
not match refuses (`json-hash-missing`/`json-hash-mismatch`), file untouched; one it cannot parse is
`run-unreadable`.

### `run.json` {#run-json}

| Field | Value |
| --- | --- |
| `id` | the run id |
| `scope` | the store paths requested, or the records taken from the roadmap; `[]` for a `--reason` run |
| `reason` | only on a `--reason` run, verbatim |
| `worktree`, `branch` | the run's worktree path and its branch `run/<id>` |
| `commit` | `HEAD` when the run started |
| `state` | `open`, `closed` or `abandoned` |
| `created`, `ended` | `YYYY-MM-DD`; `ended` once closed or abandoned |

`merge` is never stored; [`run status`](cli-run.md#run-status) and [`run list`](cli-run.md#run-list)
compute it.

### `plan.json` {#plan-json}

- `records`: every record under the scope, each with `path`, `status`, `description`, `body_hash`,
  `compliance` (`unknown`/`up_to_date`/`outdated`/`blocked`), `possibly_stale`, `verified_by` and
  `scenarios` (omitted when the record has no anchors), in the shapes [`impact`](cli-find.md#impact)
  reports.
- `outside_scope`: records outside the scope that an in-scope record depends on (a decision serving an
  in-scope spec, and the full `depends-on` chain upward), kept only when not `up_to_date` or when
  `possibly_stale`. Each with `path`, `status`, `description`, `compliance` and `needed_by`.

A `--reason` run has `records: []` and `outside_scope: []`.

### `tasks.json` {#tasks-json}

```json
{
  "version": "1",
  "tasks": [
    { "id": "task-01", "title": "Store uploads in S3", "records": ["decisions/api/data/presigned-uploads.md"],
      "depends_on": [], "expected_files": ["src/api/handlers/upload.go"] }
  ],
  "history": [ { "date": "2026-10-06", "tasks": [ ... ] } ],
  "hash": "..."
}
```

Definitions only: `id`, `title`, `records`, `depends_on`, optional `expected_files`. Never a state.
Written only by [`run tasks set`](cli-run.md#run-tasks-set).

### `tasks/<task-id>.json` {#task-execution-json}

A task's execution: `task_id`, `state` (`pending`, `in_progress`, `done` or `blocked`; a task with no
file is `pending`), `started` (`date`, `snapshot`: every changed file with its SHA-256 at
`run task start`, and `covered`: the scenarios with at least one annotation at that moment), and, once
done, `done` (`date`, `files` with `modified`/`created`/`deleted`, `checks` as
`{id, command, result, seconds?, needs?, reason?}`, `audited`, `warnings` with `unexpected_files`/
`untouched_files`). Written only by
[`run task start`](cli-run.md#run-task-start), [`run task done`](cli-run.md#run-task-done) and gaps.

### `gaps/<gap-id>.json` {#gap-json}

`id`, `question`, `kind`, `record` (for `pending`/`contradicts`), `evidence`, `blocks`, `state`
(`open` or `resolved`) and `resolved_by`. Written by [`run gap add`](cli-run.md#run-gap-add) and
[`run gap resolve`](cli-run.md#run-gap-resolve).

### Session photos

Written by [`run guard start`](cli-claude-code.md#run-guard-start). A photo is `HEAD` plus every file git
considers changed, with its content fingerprint. A pending photo older than 7 days is removed the next
time any session starts.

## `.searches/` {#searches}

One stored search per successful [`search`](cli-find.md#search), or per [`impact --files`
ranked against a task](cli-find.md#impact-ranked), or per [`impact --files --for-review`](cli-find.md#impact-for-review)
(their inputs carry `files`, the code files that chose the scope, and an empty `for`; a `--for-review`
review's model is the reviewer's, and its served records carry no hits and no `part`, and a `verdict` and
`reason` from the start, where `related` is a verdict only it gives), addressed by its `id`: the inputs (`for`, `files`, `literal`,
`questions`, `context`, `omit`), the model, every served record with its hits and its `part` as search output them (never a copy of the
record), the discarded paths, timestamps, and the verdicts [`review`](cli-find.md#review) writes: on
each marked entry, `verdict` and `reason`, the one line [`review mark`](cli-find.md#review-mark)
requires, trimmed. An entry marked by an older build has a `verdict` and no `reason`; it still loads.
`questions` is the list of `--question` values; a search stored before `--question` replaced
`--semantic` carries `"semantic": "<query>"` instead, which is read as one question, and the next write
(a `review mark`) stores it as `questions`. Lives in the main checkout; invisible to `validate`, `map`
and every search scope. Kept until a person deletes it.

Every file here is written whole, through a temporary file of its own renamed into place. Next to a
search that was marked, an empty `<id>.lock`: the operating-system lock `review mark` holds from loading
the search to rewriting its grant, so two marks of one search apply one after the other. It is never
removed; deleting it while no mark runs is harmless.

## `.grants/` {#grants}

The record paths openrecord handed to each Claude Code session, so a session reads a record only after a
command gave it the path. One folder per session id (`CLAUDE_CODE_SESSION_ID`), and inside it one file
per hand-out, `<source>-<id>.json`: `{"id", "source", "records"}`, with `records` store-relative
(`decisions/…`, `specs/…`); `input` too when the command kept it nowhere else (a legacy `impact`
grant). Each file is written whole, through a temporary file of its own renamed into place, so two
writes of one grant never share a file. The sources:

| Source | Written by | Id | Records |
| --- | --- | --- | --- |
| `review` | [`review mark`](cli-find.md#review-mark), for a search (or ranked `impact`) run in that session; [`impact --for-review`](cli-find.md#impact-for-review) itself | the search's | its served records now marked `governs`, `contradicts` or `related` |
| `prompt` | [`run guard prompt`](cli-claude-code.md#run-guard-prompt) | the event's `prompt_id` | the records the person named |
| `search` | `search` and ranked `impact` of an older build, at serve time; no longer written | the search's | its served records |
| `impact` | an unranked [`impact`](cli-find.md#impact-session) of an older build, in a session; no longer written | the query's | every record its output named but the one asked about |

A legacy file of a source no longer written is still honoured: the guard reads every grant file in the
session's folder. A hand-out is never updated, except a search's `review` grant, which every mark of that search rewrites
from its current verdicts; two hand-outs never overwrite each other. Lives in the main checkout; a run's worktree never gets a copy. Kept until a person
deletes it.

## `.embeddings/` {#embeddings}

The vectors [`search`](cli-find.md#search) received for the chunks of its scope and for each of its
`--question` values, one file per vector (`<sha256 of model and text>.f32`, little-endian 32-bit
floats), written through a temporary file and a rename. A chunk whose text has not changed is read from
here instead of being embedded again; another model never reuses these vectors. Lives in the main
checkout, so every worktree of the repository shares it, and a run's worktree never gets a copy. Ignores
itself completely. [`embeddings status`](cli-find.md#embeddings-status) counts the vectors; deleting the
directory only costs the next search its embedding requests.

A `.qmd/` directory left by an older version is no longer read by anything and can be deleted.

## `.openrecord/.env` {#env}

Project-scoped environment for search's models, read from the main checkout by every runnable command
before it runs. A missing file, or a missing `.openrecord/`, counts as empty.

```
# a comment, and the blank line above are both ignored
A="x y"
B='z'
C=$HOME
```

- One `KEY=VALUE` per line. A key matches `[A-Za-z_][A-Za-z0-9_]*`.
- `#`-prefixed and blank lines are skipped.
- One matching `'…'` or `"…"` pair is stripped from the value. Nothing else: no expansion, no `export`
  (`C=$HOME` is the literal `$HOME`).
- Any other line, `export K=v`, or a key declared twice fails the command with a `usage` finding naming
  the file and line, exit `2`, before the command does anything else.

**Precedence**, highest first:

1. The process environment.
2. `.env`.

The keys search reads: `OPENROUTER_API_KEY`, for both models, and the endpoint overrides
`OPENRECORD_EMBEDDINGS_ENDPOINT` and `OPENRECORD_JEV_ENDPOINT`.
[`embeddings status`](cli-find.md#embeddings-status) and [`jev status`](cli-find.md#jev-status) report
each key's source as `env`, `dotenv` or `unset`, never its value.
