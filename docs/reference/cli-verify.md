# CLI: checking records still hold

<!-- summary: Exact reference for `check`, `sandbox` and `compliance`. -->

`check`, `sandbox`, `compliance`. Global rules (output, exit codes, `--repo`):
[README.md](README.md#principles). File formats: [store-layout.md#checks-json](store-layout.md#checks-json),
[store-layout.md#sandbox-json](store-layout.md#sandbox-json),
[store-layout.md#compliance-files](store-layout.md#compliance-files). Why these registries exist and what
they never hold: [`../rationale/checks-and-sandbox-registries.md`](../rationale/checks-and-sandbox-registries.md).

## Resolving files to records {#files-chain}

`check run --files`, `sandbox run --files` and `compliance status --files` resolve files to records with
the same chain as [`impact --files`](cli-find.md#impact-files-mode): each file → every component whose
path contains it → the decisions filed under those components and the specs naming them. `--files`
takes space-separated files after the flag, a repeated flag, or comma-separated values, freely mixed.

All three, like `impact`, run the full `validate` check over the whole store first and refuse, with the
same findings, on any `error`.

## `check` {#check}

The registry `checks.json`. `check add` and `check remove` refuse, file untouched, with
`json-hash-missing`/`json-hash-mismatch` when `checks.json` cannot be trusted, and with
`store-write-during-task` while a run task is in progress in the same repository
([cli-run.md#writes-refused-during-a-task](cli-run.md#writes-refused-during-a-task)).

### `check add` {#check-add}

```
openrecord check add arch-layers \
  --command "go-arch-lint check" \
  --justified-by decisions/api/delivery/go-arch-lint.md \
  --enforces decisions/api/structure

openrecord check add e2e-api \
  --command "go test ./e2e/..." \
  --justified-by decisions/api/delivery/testing-strategy.md \
  --needs api
```

| Argument / flag | Value |
| --- | --- |
| `ID` | The check id. Required; refused when already declared (`check-duplicate`). |
| `--command` | The shell command. Required. A literal `{files}` in it is completed with the files at run time. |
| `--justified-by` | One existing decision path. Required. A spec, or a path that is not a record, is refused. |
| `--enforces` | A record path (ending `.md`) or a group coordinate. Optional, repeatable. Each must resolve to a record or a non-empty group. None at all = a hygiene check. |
| `--config` | A repository-relative file the tool reads. Optional, repeatable; must exist. |
| `--needs` | One sandbox id declared in `sandbox.json`. Optional (`check-needs-not-found` otherwise). |

- Creates `checks.json` when absent. Runs nothing.
- Output: `{"declared": "arch-layers", "command": "...", "justified_by": "...", "enforces": [...],
  "config": [...], "needs": "", "on_change": false}`. `on_change` is `true` when the command contains
  `{files}`.

| The command | Runs over | Example |
| --- | --- | --- |
| contains `{files}` | the touched files only | `golangci-lint run {files}` |
| does not contain `{files}` | the whole project | `go-arch-lint check`, `go test ./...` |

There is no `check edit`: remove and add again.

### `check remove` {#check-remove}

```
openrecord check remove arch-layers
```

Output: `{"removed": "arch-layers"}`.

### `check run` {#check-run}

```
openrecord check run [ID] [--files FILE...] [--per-change]
```

```
openrecord check run --files src/api/handlers/upload.go
openrecord check run arch-layers
openrecord check run e2e-api --files src/api/handlers/upload.go
```

| Argument / flag | Value |
| --- | --- |
| `ID` | Run that one check. |
| `--files` | Select every check whose `enforces` covers a record governing these files ([chain](#files-chain)). With `ID`, the files `{files}` is completed with. |
| `--per-change` | Keep only the selected checks whose command contains `{files}`. |

- At least one of `ID` or `--files` is required. An `ID` whose command contains `{files}` with no
  `--files` is a usage error.
- `{files}` is replaced with the requested files, each shell-quoted, space-separated. A command without
  `{files}` runs as is.
- Without `--per-change`, every selected check runs.
- Each check runs through `sh -c`, with the repository root as working directory. Its output is
  discarded. No check command has a timeout.
- A check with `needs` brings that sandbox up (`setup` → `start` → `ready`, no `exercise`) once for all
  selected checks needing it, runs them, and runs `stop` afterwards, always. If the sandbox never comes
  up, those checks are reported `failed` without running.

```json
{
  "files": { "src/api/handlers/upload.go": ["api"] },
  "checks": [
    { "id": "e2e-api", "command": "go test ./e2e/... -run TestUpload", "result": "passed", "seconds": 4.2, "needs": "api" },
    { "id": "lint", "command": "golangci-lint run 'src/api/handlers/upload.go'", "result": "failed", "seconds": 0.8 }
  ],
  "sandboxes": [
    { "id": "api", "steps": [
      { "step": "setup", "command": "docker compose up -d", "result": "ok", "seconds": 1.1 },
      { "step": "ready", "http": "http://localhost:8080/health", "result": "ok", "seconds": 0.3 },
      { "step": "stop", "command": "docker compose down -v", "result": "ok", "seconds": 0.4 } ] }
  ]
}
```

- `files` only with `--files`; `sandboxes` only when one was brought up. `checks` is sorted by id.
- `result` is `passed` or `failed`; no output is kept or returned.
- **Exit code:** `0` only when every selected check passed, `1` otherwise.

## `sandbox` {#sandbox}

The registry `sandbox.json`. `sandbox add`, `edit` and `remove` refuse, file untouched, with
`json-hash-missing`/`json-hash-mismatch` when `sandbox.json` cannot be trusted, and with
`store-write-during-task` while a run task is in progress in the same repository.

### `sandbox add` {#sandbox-add}

```
openrecord sandbox add api \
  --description "API with its database, to run the e2e suite and watch it work." \
  --component api \
  --setup "docker compose up -d" \
  --ready-http http://localhost:8080/health --ready-timeout 60 \
  --exercise "./scripts/smoke-api.sh" \
  --logs-source "docker compose logs api" --logs-format json \
  --stop "docker compose down -v"
```

| Argument / flag | Value |
| --- | --- |
| `ID` | The sandbox id. Required; refused when already declared. |
| `--description` | Required. |
| `--component` | A declared component id. Repeatable. |
| `--setup` | A command that prepares the environment. Repeatable. |
| `--start` | One command that starts it. At least one of `--setup`/`--start` is required. |
| `--ready-http` | A URL that answers `2xx` once it is up. Exactly one of `--ready-http`/`--ready-log`. |
| `--ready-log` | A line to wait for in its output. Exactly one of `--ready-http`/`--ready-log`. |
| `--ready-timeout` | A positive whole number of seconds. Default `60`, written explicitly. |
| `--exercise` | A command that makes the system produce real output. Repeatable. |
| `--approximates` | `specs/quality/<name>.md#<anchor>`, anchor required; the target must be a `quality` spec and the anchor one of its scenarios. Repeatable. |
| `--observes` | An existing decision path, no anchor. Repeatable. |
| `--logs-source` | A command that reads its output. Required. |
| `--logs-format` | `json` or `text`. Default `text`, written explicitly. |
| `--stop` | How to tear it down. Required. |

- Creates `sandbox.json` when absent. Runs nothing.
- Findings: the `sandbox-*` codes in [cli-store.md#finding-codes](cli-store.md#finding-codes).
- Output: the stored entry, with `declared` holding the id.

### `sandbox edit` {#sandbox-edit}

```
openrecord sandbox edit api --setup "docker compose -f compose.v2.yaml up -d"
```

- Takes the same flags as `sandbox add`. Each given flag replaces that field; the id is immutable.
- A repeatable flag given at all replaces the whole list.
- `--ready-http` or `--ready-log` replaces the whole ready condition and clears the other.
- The edited entry is validated as `sandbox add` validates.
- Output: the stored entry, with `edited` holding the id.

### `sandbox remove` {#sandbox-remove}

```
openrecord sandbox remove api
```

- Refuses, listing them, while any check's `needs` names it.
- Output: `{"removed": "api"}`.

### `sandbox run` {#sandbox-run}

```
openrecord sandbox run [ID] [--files FILE...]
```

```
openrecord sandbox run api
openrecord sandbox run --files src/api/handlers/upload.go
```

| Argument / flag | Value |
| --- | --- |
| `ID` | Run that one sandbox. |
| `--files` | Run every sandbox that `observes` a decision governing these files, `approximates` an anchor of a spec governing them, or is `needs`-ed by a check whose `enforces` covers a governing record ([chain](#files-chain)). Never selected by the sandbox's own `components`. |

Exactly one of `ID` or `--files`.

**Lifecycle:** `setup` → `start` → `ready` → `exercise` → `stop`.

- `ready` polls `ready.http` until it answers `2xx`, up to `ready.timeout` seconds. `ready.log` is not
  implemented: a sandbox declaring it fails `ready` every time.
- `logs` is not run.
- After a failed step, every later step before `stop` is `skipped`. `stop` always runs.
- Each step runs through `sh -c` in the repository root, output discarded. Only `ready` has a timeout.

```json
{
  "id": "api",
  "because": {
    "observes": [ { "path": "decisions/api/uploads/size-limit.md", "status": "accepted", "description": "..." } ],
    "approximates": [ { "anchor": "upload-speed", "measure": "p95 < 10s" } ],
    "needed_by": ["e2e-api"]
  },
  "steps": [
    { "step": "setup", "command": "docker compose up -d", "result": "ok", "seconds": 1.1 },
    { "step": "ready", "http": "http://localhost:8080/health", "result": "ok", "seconds": 0.3 },
    { "step": "exercise", "command": "k6 run upload.js", "result": "ok", "seconds": 9.8 },
    { "step": "stop", "command": "docker compose down -v", "result": "ok", "seconds": 0.4 }
  ]
}
```

- `because` carries only the keys that apply. With `ID`, it is computed against the whole store.
- With `--files`, the output is `{"files": {...}, "sandboxes": [ <one object as above per sandbox> ]}`.
- **Exit code:** `0` when every step from `setup` through `stop` completed without failing. It never
  judges the output.

## `compliance` {#compliance}

Whether a record's code is known to still hold. Event format and who writes events:
[store-layout.md#compliance-files](store-layout.md#compliance-files). Events are written only by
[`run task done`](cli-run.md#run-task-done) and [`run gap add --blocks`](cli-run.md#run-gap-add); there
is no command to log one by hand. Why:
[`../rationale/compliance-is-computed.md`](../rationale/compliance-is-computed.md).

### States {#compliance-states}

Computed on every call from the events and the record's **current** `body-hash`; never stored.

| State | Rule |
| --- | --- |
| `unknown` | No compliance file, or one with no events. |
| `up_to_date` | The latest fulfilled event (`implemented`/`adopted`/`verified`) has the current body-hash, and no later `blocked` event on that same body-hash. |
| `blocked` | The latest event is `blocked` and its body-hash matches the current one. |
| `outdated` | There is a fulfilled event, but the latest relevant one's body-hash no longer matches. |

A `blocked` event whose body-hash no longer matches does not count: the state falls back to `outdated`
when a fulfilled event exists, `unknown` otherwise.

### `possibly_stale` {#possibly-stale}

A flag on any state except `unknown`: code owned by the record's component changed since the record's
compliance file was last committed, and the record did not change.

- **Owner**: a changed file's most specific component (longest matching path prefix), never every
  containing component. A decision's component is the folder it is filed under; a spec's are its
  `components` (any one matching suffices).
- **Reference point**: `git log -1 --format=%H -- .openrecord/compliance/<record path>.json`.
- **Committed changes**: `git diff <reference>..HEAD -- <changed paths>`, filtered by owner. Skipped
  when the compliance file was never committed.
- **Uncommitted changes**: `git status --porcelain --untracked-files=all`, filtered by owner. Always
  checked.
- Any change counts, with no threshold. Dates are never used.
- Outside a git repository, `possibly_stale` is always empty.

### `compliance status` {#compliance-status}

```
openrecord compliance status [--files FILE...]
```

```
openrecord compliance status
openrecord compliance status --files src/api/handlers/upload.go
```

| Flag | Value |
| --- | --- |
| `--files` | Report only the records governing these files ([chain](#files-chain)). |

```json
{
  "files": { "src/api/handlers/upload.go": ["api"] },
  "unknown": ["specs/flow/export-report.md"],
  "outdated": ["decisions/api/data/presigned-uploads.md"],
  "blocked": [
    { "path": "specs/flow/bulk-delete.md",
      "blocked_by": [ { "kind": "pending", "record": "decisions/api/uploads/virus-scan.md" } ] }
  ],
  "possibly_stale": ["specs/flow/upload-file.md"],
  "up_to_date": 12
}
```

- `files` only with `--files`.
- `unknown`, `outdated`, `possibly_stale`: sorted path lists.
- `blocked`: sorted `{path, blocked_by}`, with the `blocked-by` entries of the event that blocked it.
- `up_to_date`: a count.
- Refuses on any `error` in the store, with its findings.
