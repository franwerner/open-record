# CLI: navigating and writing the store

<!-- summary: Exact reference for `map`, `component`, `actor`, `level`, `record`, `validate`, `concerns`, `verification`, `version`, and every finding code. -->

`map`, `component`, `actor`, `level`, `record`, `validate`, `concerns`, `verification`, `version`, and
every finding code. Global rules (output, exit codes, `--repo`): [README.md](README.md#principles).
File formats: [store-layout.md](store-layout.md), [record-decision.md](record-decision.md),
[record-spec.md](record-spec.md).

## Coordinates {#coordinates}

A coordinate is a path inside `.openrecord/`; its first segment is the store (`decisions` or `specs`).
An empty coordinate is the root. A malformed one, or one that does not exist, is `invalid-coordinate`.

```
openrecord map                            → decisions, specs
openrecord map --for decisions            → the components
openrecord map --for decisions/api        → api's concerns
openrecord map --for decisions/api/data   → subgroups and loose records
openrecord map --for specs                → the five types
openrecord map --for specs/flow           → subgroups and loose capabilities
openrecord map --for specs/flow/checkout  → the subgroup's capabilities
```

## `map` {#map}

```
openrecord map [--for COORDINATE]
```

| Flag | Value |
| --- | --- |
| `--for` | A coordinate. Default: the root. |

Lists the children of one level, read from each child's frontmatter (an `INDEX.md` for a folder, the
record itself for a file). Never the body, never counts.

```json
{
  "for": "decisions/api/data",
  "entries": [
    {
      "kind": "group",
      "path": "decisions/api/data/queries",
      "title": "Queries",
      "description": "How queries are written and where they live. Descend here if you touch the query layer."
    },
    {
      "kind": "record",
      "path": "decisions/api/data/orm-vs-hand-written-sql.md",
      "title": "Hand-written SQL over an ORM",
      "description": "Persistence uses hand-written SQL; no ORM sits between the domain and the database.",
      "status": "accepted"
    }
  ]
}
```

- `kind` is `group` (descend) or `record` (open). `status` is present on records; `components` on specs.
- `notes` (optional) carries findings about the level that do not stop the listing.
- `--for` naming a record file (`decisions/api/data/queries.md`) fails with `invalid-coordinate` and the
  message `decisions/api/data/queries.md is a record — open it. The level holding it is
  decisions/api/data`.
- A positional argument is a usage error.

## `component` {#component}

Declares the surfaces of the project in `components.json` ([format](store-layout.md#components-json)).
Every `component` write refuses, file untouched, with `json-hash-missing` or `json-hash-mismatch` when
the existing `components.json` cannot be trusted.

### `component add` {#component-add}

```
openrecord component add api \
  --path src/api \
  --title "API" \
  --description "The HTTP surface. Descend here if you touch endpoints or request/response contracts."
```

| Argument / flag | Value |
| --- | --- |
| `ID` | The component id. Required. |
| `--path` | A repository-relative directory this component owns. Repeatable; at least one required. |
| `--title` | Required. Written to `decisions/<id>/INDEX.md`. |
| `--description` | Required. Written to `decisions/<id>/INDEX.md`. |

- Creates `.openrecord/` and `components.json` when absent (this is how a store is created), adds the
  entry, and creates `decisions/<id>/INDEX.md`. Touches nothing under `specs/`.
- Refuses an id already declared.
- Output: `{"declared": "api", "paths": ["src/api"], "index": "decisions/api/INDEX.md"}`.

### `component edit` {#component-edit}

```
openrecord component edit api --description "The HTTP surface. Descend here if you touch endpoints or the payment webhook."
```

| Argument / flag | Value |
| --- | --- |
| `ID` | A declared component id. Required. |
| `--title` | Replaces the title in `decisions/<id>/INDEX.md`. |
| `--description` | Replaces the description in `decisions/<id>/INDEX.md`. |

- At least one flag. The id and the paths are unchanged; there is no `--path`.
- An undeclared id is a usage error.
- Output: `{"edited": "api", "title": "...", "description": "..."}`.

### `component remove` {#component-remove}

```
openrecord component remove api
```

- Removes the declaration and `decisions/<id>/`.
- Refuses, naming what holds it, while records live under `decisions/<id>/` or any spec lists the id in
  `components`.
- Output: `{"removed": "api"}`.

### `component owners` {#component-owners}

```
openrecord component owners src/api/handlers/user.go
```

Resolves a repository path to the component that owns it (longest matching path prefix).

```json
{
  "path": "src/api/handlers/user.go",
  "owner": "api",
  "map": "decisions/api",
  "specs": ["specs/flow/checkout/place-an-order.md", "specs/rule/usage-limits.md"]
}
```

- `map`: the coordinate of the owner's decisions.
- `specs`: every spec whose `components` names the owner.
- A path no component owns: `{"path": "...", "owner": null, "declared": [<every component id>], "specs": []}`.

## `actor` {#actor}

Declares who can initiate a `flow` or a `process`, in `actors.json` ([format](store-layout.md#actors-json)).
Every `actor` write refuses, file untouched, with `json-hash-missing` or `json-hash-mismatch` when the
existing `actors.json` cannot be trusted. Mention syntax and the related findings:
[record-decision.md#actors](record-decision.md#actors), [record-spec.md#initiated-by](record-spec.md#initiated-by).

### `actor add` {#actor-add}

```
openrecord actor add administrator --kind human --description "Manages users and content." --alias admin
```

| Argument / flag | Value |
| --- | --- |
| `ID` | Lowercase letters, digits and hyphens. Required. |
| `--kind` | `human`, `external-system` or `time`. Required. |
| `--description` | Required. |
| `--alias` | A word prose names this actor with. Repeatable, optional. Drives `unmarked-actor-mention`. |

- Creates `actors.json` when absent.
- Refuses an id already declared, or an alias already claimed by another actor.
- Output: `{"declared": "administrator", "kind": "human", "description": "...", "aliases": ["admin"]}`.

### `actor edit` {#actor-edit}

```
openrecord actor edit administrator --description "Manages users, content and billing." --alias admin
```

| Argument / flag | Value |
| --- | --- |
| `ID` | A declared actor id. Required; immutable. |
| `--kind` | Replaces the kind. Refused, listing the files, when a `flow` or `process` naming this actor in `initiated-by` would then fail `initiated-by-wrong-kind`. |
| `--description` | Replaces the description. |
| `--alias` | Given at least once, replaces the whole alias list. |

Output: `{"edited": "administrator", "kind": "...", "description": "...", "aliases": [...]}`.

### `actor remove` {#actor-remove}

```
openrecord actor remove administrator
```

- Refuses, listing where, while the actor appears in any `initiated-by` or any `@actor:` mention.
- Output: `{"removed": "administrator"}`.

## `level` {#level}

### `level add` {#level-add}

```
openrecord level add decisions/api/security
openrecord level add specs/flow
openrecord level add decisions/api/our-own-thing --title "Our own thing" --description "Descend here if ..."
openrecord level add specs/flow/checkout --title "Checkout" --description "Descend here if ..."
```

| Argument / flag | Value |
| --- | --- |
| `COORDINATE` | The level to create: a concern, a spec type, or a subgroup. Required. |
| `--title` | The level's title. |
| `--description` | When to descend into it. |

Creates the folder and its `INDEX.md` ([format](store-layout.md#index-md)). Usage errors: the
`INDEX.md` already exists; the parent level does not exist; the coordinate is a store root; the
coordinate is a component (`decisions/<id>`, created by [`component add`](#component-add)).

| Level | Title and description come from | `source` |
| --- | --- | --- |
| A concern in the catalogue ([`concerns`](#concerns)) | The catalogue, unless the flags override them | `catalogue` |
| One of the five spec types | The binary, unless the flags override them | `shipped` |
| Any other concern, or any subgroup | `--title` and `--description`, both required | `given` |

Output: `{"created": "decisions/api/security", "title": "...", "description": "...", "source": "catalogue"}`.

## `record` {#record}

Records are written only through these two commands. Both refuse while any run has a task
`in_progress` in the same repository (`store-write-during-task`, see
[cli-run.md#writes-refused-during-a-task](cli-run.md#writes-refused-during-a-task)).

### `record write` {#record-write}

```
openrecord record write decisions/api/security/rate-limiting.md \
  --title "Rate limiting at the gateway" \
  --description "Rate limiting is applied at the gateway, not in each handler." \
  --status accepted \
  --body-file ./body.md
```

| Argument / flag | On | Value |
| --- | --- | --- |
| `PATH` | all | The record's path inside the store, ending `.md`. Required. |
| `--title` | all | Required. |
| `--description` | all | Required. |
| `--status` | all | `accepted` (default) or `pending`. |
| `--body-file` | all | A file holding the body. Exactly one of `--body-file`/`--body`. |
| `--body` | all | The body, inline. Exactly one of `--body-file`/`--body`. |
| `--components` | spec | A component id. Repeatable. Required on a spec. |
| `--initiated-by` | `flow`, `process` | An actor id. Repeatable. Required on these types, forbidden on others. |
| `--qualifies` | `quality` | A functional spec path, optionally `#anchor`. Repeatable. |
| `--serves` | decision | A spec path. Repeatable. |
| `--depends-on` | decision | A decision path. Repeatable. |

- Validates the frontmatter and the body against the record's kind and type
  ([record-decision.md](record-decision.md), [record-spec.md](record-spec.md)) and writes only when no
  `error` results. Stamps `body-hash`.
- Replaces an existing file without a flag. Refuses with `body-hash-mismatch`, file untouched, when the
  existing file's body does not match its stamped `body-hash`.
- Under [`protect`](cli-claude-code.md#protect), use `--body`: `--body-file` with `<(...)` or `$(...)`
  stays sandboxed and cannot write `.openrecord/`.

Output on a spec:

```json
{
  "written": "specs/flow/user-signup.md",
  "warnings": [],
  "anchors": ["password-too-short", "email-already-registered"],
  "served_by": []
}
```

Output on a decision:

```json
{
  "written": "decisions/api/data/postgres.md",
  "warnings": [],
  "dependents": ["decisions/api/data/atlas-migrations.md", "decisions/api/data/pgx.md"]
}
```

- `warnings`: warning findings from validation.
- `anchors` (spec only): every scenario and transition anchor, in document order.
- `served_by` (spec only): every decision whose `serves` names it.
- `dependents` (decision only): every decision that depends on it, directly or transitively.

On refusal, exit `1` and nothing written:

```json
{ "written": null, "path": "specs/flow/user-signup.md", "findings": [ ... ] }
```

### `record edit` {#record-edit}

```
openrecord record edit decisions/api/security/rate-limiting.md \
  --section "## Alternatives" \
  --body-file ./new-alternatives.md
```

| Argument / flag | Value |
| --- | --- |
| `PATH` | An existing record. Required. |
| `--section` | The `##` heading of the section to replace, e.g. `"## Alternatives"`. Needs `--body` or `--body-file`. |
| `--body-file` / `--body` | The new section contents. Exclusive; each needs `--section`. |
| `--title`, `--description`, `--status` | Replace that frontmatter field. |
| `--components`, `--initiated-by`, `--qualifies`, `--serves`, `--depends-on` | Given at least once, replace that whole list. |

- Before applying anything, refuses with `body-hash-mismatch`, file untouched, when the body on disk does
  not match its stamped `body-hash`.
- Swaps the section, applies the frontmatter changes, re-stamps `body-hash`, revalidates the whole file
  (including anchor collisions with untouched sections), and writes only when no `error` results.
- To replace the whole body, use `record write`.
- Output: `{"edited": "<path>", "section": "<heading>", "warnings": [...]}` plus `anchors` and
  `served_by` on a spec, `dependents` on a decision. Refusal: `{"edited": null, "path": ..., "findings": [...]}`, exit `1`.

## `validate` {#validate}

```
openrecord validate                        → the whole store
openrecord validate --for decisions/api    → api and everything below it
```

| Flag | Value |
| --- | --- |
| `--for` | A coordinate. Default: the whole store. |

Walks records, `INDEX.md` files, `components.json`, `actors.json`, `checks.json`, `sandbox.json`,
`workspace.json` and `compliance/`, and scans the repository for `@record:` annotations
([scope](record-decision.md#annotation-scope)). Never walks `runs/`.

```json
{
  "for": "",
  "findings": [
    {
      "code": "branch-anchor-not-found",
      "severity": "error",
      "path": "specs/flow/user-signup.md",
      "message": "Branch anchored to step [7]; the flow has 4 steps."
    },
    {
      "code": "component-path-missing",
      "severity": "warning",
      "path": "components.json",
      "message": "Component 'ui' declares src/ui, which does not exist in the repository."
    }
  ]
}
```

- With `--for`, annotation findings are limited to annotations whose target is inside the coordinate.
- **Exit code:** non-zero when any finding is an `error`; `0` with warnings only.

### Finding codes {#finding-codes}

Every finding `validate` and the writers report. Severity is `error` unless marked.

**Store structure and frontmatter**

| Code | What it catches |
| --- | --- |
| `invalid-coordinate` | A coordinate that is malformed or does not exist. |
| `invalid-frontmatter` | Frontmatter absent or malformed, or an `INDEX.md` with a field other than `title`/`description`. |
| `index-missing-description` | An `INDEX.md` with no `title` or no `description`. |
| `index-has-body` | An `INDEX.md` with a body. |
| `unexpected-nesting` | A folder deeper than the layout allows; nothing below it is read. |
| `concern-too-flat` (warning) | Many loose records in one concern. |
| `orphan-component-folder` | A folder under `decisions/` with no declared component. |
| `store-format-unknown` | A file declares a store format this build does not understand. |
| `body-hash-missing` | A record has no `body-hash`. |
| `body-hash-mismatch` | A record's body does not match its `body-hash`. |
| `json-hash-missing` | A JSON file the binary writes has no `hash`. |
| `json-hash-mismatch` | A JSON file's `hash` does not match, or the file is not byte-for-byte what the binary writes. |

**Components and actors**

| Code | What it catches |
| --- | --- |
| `components-undeclared` | Something needs `components.json` and it does not exist. |
| `components-unreadable` | `components.json` cannot be parsed. |
| `component-duplicate` | An id declared more than once. |
| `component-without-paths` | A component with no `paths`. |
| `component-path-missing` (warning) | A declared directory that does not exist. |
| `undeclared-component` | A spec naming a component that is not declared. |
| `empty-components` | A spec with no components. |
| `actors-undeclared` | Something needs an actor and `actors.json` does not exist. |
| `actors-unreadable` | `actors.json` cannot be parsed. |
| `actor-duplicate` | An actor id declared more than once. |
| `actor-alias-duplicate` | An alias claimed by two actors. |
| `actor-invalid-kind` | A `kind` outside `human`, `external-system`, `time`. |
| `actor-mention-unknown` | `@actor:<id>` naming an undeclared actor. |
| `unmarked-actor-mention` (warning) | An actor's id or alias written without `@actor:`. |
| `initiated-by-missing` | A `flow` or `process` with no `initiated-by`. |
| `initiated-by-forbidden` | `initiated-by` on `lifecycle`, `rule`, `quality` or a decision. |
| `initiated-by-duplicate` | The same actor twice in one `initiated-by`. |
| `initiated-by-unknown-actor` | An `initiated-by` id not declared in `actors.json`. |
| `initiated-by-wrong-kind` | A non-`human` actor on a `flow`, or a `human` actor on a `process`. |
| `initiated-by-not-mentioned` | An `initiated-by` actor never written as `@actor:<id>` in the body. |

**Record body and relations**

| Code | What it catches |
| --- | --- |
| `missing-section` | A required section is absent. |
| `unexpected-section` | A `##` section the record's kind or type does not allow. |
| `branch-anchor-not-found` | A branch anchored to a step the flow does not have. |
| `unreachable-state` / `dead-end-state` (warning) | A lifecycle state with no way in, or no way out. |
| `duplicate-anchor` | Two scenarios or transitions that produce the same anchor. |
| `empty-anchor` | A scenario name or state with no letters or digits. |
| `malformed-scenario` | A scenario missing `GIVEN`/`WHEN`/`THEN`, or `MEASURE` on a `quality` spec. |
| `verified-in-invalid` | A `VERIFIED-IN` value outside `pre-release`, `production`, `manual`. |
| `verified-in-not-quality` | A `VERIFIED-IN` line outside a `quality` spec. |
| `quality-unverified` (warning) | A `quality` scenario with no `VERIFIED-IN`, check or sandbox covering it. |
| `qualifies-not-found` | `qualifies` names a spec that does not exist. |
| `qualifies-anchor-not-found` | `qualifies` names an anchor the target does not have. |
| `qualifies-not-functional` | `qualifies` points at a `quality` spec. |
| `qualifies-not-quality` | `qualifies` on a spec that is not `quality`. |
| `serves-not-found` | `serves` names a record that does not exist. |
| `serves-not-spec` | `serves` names something other than a spec. |
| `depends-on-not-found` | `depends-on` names a record that does not exist. |
| `depends-on-not-decision` | `depends-on` names something other than a decision. |
| `depends-on-pending` | `depends-on` names a `pending` decision. |
| `depends-on-cycle` | `depends-on` edges form a cycle. |
| `annotation-record-not-found` | `@record:<path>` names no record. |
| `annotation-anchor-not-found` | `@record:<path>#<anchor>` names an anchor the record does not have. |

**Checks, sandboxes, compliance, workspace**

| Code | What it catches |
| --- | --- |
| `checks-undeclared` | Something needs a check and `checks.json` does not exist. |
| `checks-unreadable` | `checks.json` cannot be parsed. |
| `check-duplicate` | A check id declared more than once. |
| `check-without-command` | A check with no `command`. |
| `check-justified-by-missing` | A check with no `justified-by`. |
| `check-justified-by-not-found` | `justified-by` names a record that does not exist. |
| `check-justified-by-not-decision` | `justified-by` names a record that is not a decision. |
| `check-enforces-not-found` | `enforces` names a record or coordinate that does not exist. |
| `check-enforces-empty-group` | `enforces` names a group with nothing filed in it. |
| `check-config-not-found` | A `config` file that does not exist. |
| `check-needs-not-found` | `needs` names a sandbox not declared in `sandbox.json`. |
| `sandbox-undeclared` | Something needs a sandbox and `sandbox.json` does not exist. |
| `sandbox-unreadable` | `sandbox.json` cannot be parsed. |
| `sandbox-duplicate` | A sandbox id declared more than once. |
| `sandbox-without-description` | A sandbox with no `description`. |
| `sandbox-without-setup-or-start` | A sandbox with neither `setup` nor `start`. |
| `sandbox-ready-missing` | Neither `ready.http` nor `ready.log`. |
| `sandbox-ready-ambiguous` | Both `ready.http` and `ready.log`. |
| `sandbox-ready-timeout-invalid` | `ready.timeout` is not a positive whole number of seconds. |
| `sandbox-logs-missing` | No `logs.source`. |
| `sandbox-logs-format-invalid` | `logs.format` is not `json` or `text`. |
| `sandbox-stop-missing` | No `stop`. |
| `sandbox-undeclared-component` | `components` names an undeclared component. |
| `sandbox-approximates-not-found` | `approximates` names a spec or anchor that does not exist, or has no `#anchor`. |
| `sandbox-approximates-not-quality` | `approximates` points at a spec that is not `quality`. |
| `sandbox-approximates-anchor-not-found` | `approximates` names an anchor that is not a scenario of the target. |
| `sandbox-observes-not-found` | `observes` names a record that does not exist. |
| `sandbox-observes-not-decision` | `observes` names a record that is not a decision. |
| `compliance-*` | Compliance file findings: [store-layout.md#compliance-files](store-layout.md#compliance-files). |
| `workspace-unreadable` | `workspace.json` cannot be read or parsed. |
| `workspace-command-empty` | A prepare command is empty. |
| `workspace-command-duplicate` | The same prepare command twice. |

**Command-level codes** (reported by a command, not by `validate`)

| Code | Reported by |
| --- | --- |
| `usage` | Any command called wrong; exit `1` when the command rejects its own flags or arguments, `2` when caught before dispatch (see [exit codes](README.md#exit-codes)). |
| `unknown-command` | An unknown command; exit `2`. |
| `not-implemented` | A declared command with no implementation yet. |
| `record-not-found` | [`impact`](cli-find.md#impact) given a path that is not a record; exit `2`. |
| `embeddings-unavailable`, `jev-unavailable` | [`search`](cli-find.md#search). |
| `reviewer-unavailable` | [`impact --for-review`](cli-find.md#impact-for-review): Claude Code is not installed, or its session failed, did not answer in time, or answered twice with something it was not asked for. |
| `search-not-found`, `record-not-in-search` | [`review`](cli-find.md#review). |
| `run-*`, `task-*`, `gap-*`, `scope-not-found`, `roadmap-empty`, `store-write-during-task` | [`run`](cli-run.md#run-codes). |

## `concerns` {#concerns}

```
openrecord concerns
openrecord concerns security
openrecord concerns security/rate-limiting
```

Takes no flags and at most one argument. Output is always JSON on stdout.

| Argument | Output |
| --- | --- |
| none | `[{"id", "description"}, ...]` — the ten concerns, in catalogue order |
| `<concern>` | `{"id", "description", "boundaries": [string], "topics": [{"id", "summary"}]}` |
| `<concern>/<topic>` | `{"concern", "id", "summary"}` |

- `description` is the default index description `level add` writes for a new concern folder.
- `boundaries` says what belongs to a neighbouring concern or to a spec instead; it may be empty.
- An unknown concern or topic, more than one argument, or any flag is a `usage` error (exit 1) naming
  the valid ids.

The data is `internal/catalogue/concerns.json`, embedded in the binary; it never enters a project. How an
agent uses it: `deploy/_shared/concerns.md`. Why: [`../rationale/catalogues-ship-in-the-binary.md`](../rationale/catalogues-ship-in-the-binary.md).

## `verification` {#verification}

```
openrecord verification
openrecord verification --gate quality
openrecord verification flow/main-flow
```

| Flag | Value |
| --- | --- |
| `--gate` | `functional`, `quality` or `decisions`: list that gate and its keys. |

Output is always JSON on stdout.

| Form | Output |
| --- | --- |
| none | `{"gates": [...], "lands": [...], "classes": [...], "keys": {"functional": [...], "quality": [...], "decisions": [...]}}` |
| `--gate <gate>` | `{"gate": {...}, "keys": [...]}` |
| `<key>` | one entry |

A key is `<spec-type>/<aspect>` for a functional spec (`flow/main-flow`, `lifecycle/transitions`...), a
bare attribute for a `quality` spec (`latency`, `accessibility`...), or `<concern>/<topic>` for a decision
(`security/rate-limiting`...): every decision key is a topic of [`concerns`](#concerns), and every topic
has one.

An entry: `key`, `gate`, `question` (absent for `decisions`, whose question is the concern topic),
`binds_to`, `record_must_say`, `mechanism`, `lands`, `class`, optional `class_note`, `examples` (a list;
examples only, never a choice of tool).

Vocabulary:

| Field | Values |
| --- | --- |
| `gate` | `functional` (11 entries), `quality` (16), `decisions` (60); each gate carries `title`, `keyed_by`, `example`, `note` |
| `lands` | `on-change`, `pre-merge`, `pre-release`, `production`, `manual` — the same values a `quality` spec's `VERIFIED-IN` uses (three of them); each carries `means` and `checks_registry` |
| `class` | `full-check`, `partial-check+audit`, `manual-only`, reported separately, never folded into "passed"; each carries `means` and `assigned_when` |

- An unknown key is a `usage` error (exit 1) listing the valid keys of the gate its shape points at, or
  every key. An unknown gate, a key together with `--gate`, or more than one key is also a `usage` error.

The data is `internal/verification/verification.json`, embedded in the binary. How an agent uses it:
`deploy/_shared/verification.md`. Why: [`../rationale/catalogues-ship-in-the-binary.md`](../rationale/catalogues-ship-in-the-binary.md).

## `version` {#version}

```
openrecord version
```

```json
{ "version": "0.1.0", "commit": "847a465", "date": "2026-08-31T15:19:05Z", "store_format": "1" }
```

- `store_format`: the store format this build understands ([store-layout.md#format](store-layout.md#format)).
- A build without stamped values reports `dev` for `version` and `unknown` for `commit` and `date`.
