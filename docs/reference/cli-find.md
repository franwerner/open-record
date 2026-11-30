# CLI: finding what governs a change

`impact`, `grep`, `search`, `review`, `diagram`, `qmd`, `jev`. Global rules (output, exit codes,
`--repo`): [README.md](README.md#principles). Coordinates: [cli-store.md#coordinates](cli-store.md#coordinates).

## `impact` {#impact}

```
openrecord impact PATH [--only SECTIONS]
openrecord impact --files FILE... [--only SECTIONS]
```

| Argument / flag | Value |
| --- | --- |
| `PATH` | A record path inside the store. Record mode. |
| `--files` | One or more repository files. Files mode. Every argument after it up to the next flag is a file; the flag may also be repeated or comma-separated. Exclusive with `PATH`. |
| `--only` | Comma-separated section names to keep. The identity key (`record` or `files`) always stays. A name that is not a section of the mode is a usage error. |

`impact` follows only declared, validated links (`components`, `initiated-by`, `qualifies`, `serves`,
`depends-on`, `enforces`, `needs`, `@record:` annotations, `approximates`, `VERIFIED-IN`). It runs
nothing.

### Validation first {#impact-validation}

Both modes run the full `validate` check over the **whole** store first.

| Situation | Result |
| --- | --- |
| Record mode: `PATH` is not a record in the store | `record-not-found`, exit `2` |
| `validate` finds an `error` anywhere | Refused: exit `1`, the raw argument plus `findings`, no neighbourhood |
| `validate` finds only warnings | The neighbourhood is built |
| `checks.json` / `sandbox.json` / `actors.json` absent | The matching sections are empty |

```json
{
  "record": "specs/flow/sign-up.md",
  "findings": [
    { "code": "body-hash-mismatch", "severity": "error",
      "path": "decisions/api/data/pgx.md", "message": "..." }
  ]
}
```

### Record mode {#impact-record-mode}

```
openrecord impact decisions/api/data/postgres.md
```

```json
{
  "record": {
    "path": "decisions/api/data/postgres.md",
    "status": "accepted",
    "description": "Account data is stored in Postgres."
  },
  "serves": [],
  "depends_on": [],
  "dependents": [
    {
      "path": "decisions/api/data/pgx.md",
      "status": "accepted",
      "description": "Database access goes through pgx, never database/sql.",
      "dependents": [
        {
          "path": "decisions/api/data/atlas-migrations.md",
          "status": "accepted",
          "description": "Every schema change is an Atlas migration, applied in order.",
          "dependents": []
        }
      ]
    }
  ],
  "verified_by": [],
  "annotated_in": []
}
```

Sections by record type. A section that does not apply is absent; an applicable empty section is `[]`
or `{}`.

| Record | Sections |
| --- | --- |
| Functional spec (`flow`, `rule`, `lifecycle`, `process`) | `initiated_by` (`flow`/`process` only) · `qualified_by` · `served_by` · `verified_by` · `annotated_in` · `scenarios` |
| `quality` spec | `qualifies` · `served_by` · `verified_by` · `annotated_in` · `scenarios` · `verification` |
| Decision | `serves` · `depends_on` · `dependents` · `verified_by` · `annotated_in` |

| Section | Content |
| --- | --- |
| `initiated_by` | Each `initiated-by` actor as `{id, kind, description}`. |
| `qualified_by` | Each `quality` spec whose `qualifies` names this spec: `path`, `status`, `description`, `qualifies` (this spec's anchors it names; `[]` = whole spec), `verification`. |
| `qualifies` | This `quality` spec's own targets, each with its anchor when given. |
| `served_by` | Each decision whose `serves` names this spec, with its own `depends_on`/`dependents` chains. |
| `serves` | The specs this decision serves. |
| `depends_on` | The full `depends-on` chain upward, nested. |
| `dependents` | The full chain of decisions depending on this one, nested. |
| `verified_by` | Each check whose `enforces` covers this record (whole path or a containing group), as `{id, command, needs?}`. |
| `annotated_in` | `file:line` of each `@record:` annotation naming this record with no `#anchor`. |
| `scenarios` | Present only when the record has anchors: anchor → list of `file:line` annotations naming it (`[]` = none). |
| `verification` | Each of a `quality` spec's scenario anchors → `{checks, sandboxes, verified_in}`: checks enforcing the spec, sandboxes whose `approximates` names that anchor, the `VERIFIED-IN` value. |

- Every listed record carries only `path`, `status` and `description`, never the body.
- Every link is one hop, except `depends-on`, followed as a full chain in both directions.

```json
"qualified_by": [
  { "path": "specs/quality/sign-up-speed.md", "status": "accepted",
    "description": "Sign-up stays fast under load.", "qualifies": [],
    "verification": {
      "fast-enough": { "checks": [], "sandboxes": ["load-sandbox"] }
    } }
]
```

### Files mode {#impact-files-mode}

```
openrecord impact --files src/api/handlers/upload.go src/web/upload/form.tsx
```

```json
{
  "files": {
    "src/api/handlers/upload.go": ["api", "root"],
    "src/web/upload/form.tsx": ["root", "web"]
  },
  "decisions": {
    "root": [
      { "path": "decisions/root/structure/go.md", "status": "accepted",
        "description": "The service is written in Go.",
        "verified_by": [ { "id": "lint-go", "command": "golangci-lint run {files}" } ],
        "annotated_in": [] }
    ]
  },
  "specs": [
    { "path": "specs/flow/upload-file.md", "status": "accepted",
      "description": "A visitor uploads a file through the API and sees it in the web UI.",
      "components": ["api", "web"],
      "verified_by": [ { "id": "e2e-upload", "command": "go test ./e2e/upload/..." } ],
      "annotated_in": [],
      "scenarios": {
        "upload-succeeds": ["tests/upload.spec.ts:1"],
        "format-not-allowed": []
      } }
  ]
}
```

| Key | Content |
| --- | --- |
| `files` | Each requested path (normalised as `component owners` does) → **every** component whose path contains it, not only the most specific. `[]` = no component. A path need not exist on disk. |
| `decisions` | Component id → each decision filed under it, for every component in `files`: `path`, `status`, `description`, `verified_by`, `annotated_in`. |
| `specs` | Every spec naming one of those components, plus every `quality` spec whose `qualifies` names one of them. Each once, with `components`, `verified_by`, `annotated_in`, `scenarios` (when anchored), and on `quality` specs `qualifies` and `verification`. |

### `--only` {#impact-only}

```
openrecord impact specs/flow/sign-up.md --only verified_by,annotated_in
openrecord impact --files src/api/handlers/upload.go --only specs
```

### Exit codes {#impact-exit-codes}

| Exit | Meaning |
| --- | --- |
| `0` | The neighbourhood was built, possibly with warnings. |
| `1` | An `error` in the store, or invalid arguments (a bad `--only` name, `--files` with a record path, neither given). |
| `2` | Record mode: the argument is not a record (`record-not-found`). |

## `grep` {#grep}

```
openrecord grep TERM --for COORDINATE
```

```
openrecord grep "rate limit" --for decisions/api
```

| Argument / flag | Value |
| --- | --- |
| `TERM` | The literal text to find. Required. |
| `--for` | A coordinate. Required. |

`--for` is **required** — there is no unscoped search. A bare `decisions` coordinate (the decisions
root, with no component) is rejected with a usage error; name a component, `decisions/<component>`.
`openrecord map --for decisions` lists the declared components.

```json
{
  "term": "rate limit",
  "for": "decisions/api",
  "matches": [
    { "path": "decisions/api/security/rate-limits/at-the-gateway.md", "kind": "record", "line": 12, "text": "...", "hits": 6 },
    { "path": "decisions/api/security/INDEX.md", "kind": "group", "line": 3, "text": "...", "hits": 1 }
  ]
}
```

- One entry per file: `line` and `text` are the first matching line, `hits` the number of matching
  lines.
- `INDEX.md` files are searched; `kind` is `group` for an index and `record` for a record.

## `search` {#search}

```
openrecord search --for COORDINATE --literal TERM --semantic QUERY --context TEXT [--omit PATH]
```

```
openrecord search --for decisions/api \
  --literal "rate limit" \
  --semantic "rate limiting policy" \
  --context "adding a per-user rate limit to the signup endpoint"

openrecord search --for decisions/api --for decisions/cli \
  --literal "rate limit" --semantic "rate limiting" --context "..." \
  --omit decisions/api/security/rate-limits/at-the-gateway.md
```

| Flag | Value |
| --- | --- |
| `--for` | A coordinate. Required, repeatable; the scope is the union. |
| `--literal` | A literal term, matched verbatim. Required, repeatable: 1 to 10 non-blank terms, never split on commas. |
| `--semantic` | A query for meaning, sent to qmd. Required, one value. |
| `--context` | The task text every record is scored against by Jev. Required, one value. |
| `--omit` | A scoped record path to exclude. Repeatable, one path each, never split on commas. |

`--for` is **required** — there is no unscoped search. A bare `decisions` coordinate is rejected too,
as in [`grep`](#grep): name a component. `openrecord map --for decisions` lists the declared
components. No positional argument is accepted.

**Requirements.** qmd and `OPENROUTER_API_KEY` are both required; there is no degraded mode. Each of
these fails the whole command before anything is served or stored, naming the fix:

| Situation | Code | Fix |
| --- | --- | --- |
| `OPENROUTER_API_KEY` unset or empty, or the Jev request fails | `jev-unavailable` | set the key; [`jev status`](#jev-status) |
| qmd absent or not usable | `qmd-unavailable` | [`qmd install`](#qmd-install) |
| The project's collections are not indexed | `qmd-not-indexed` | [`qmd index`](#qmd-index) |

The not-indexed case fails before any Jev request is built. Why both are required:
[`../rationale/search-needs-qmd-and-jev.md`](../rationale/search-needs-qmd-and-jev.md).

### Serving rule {#search-serving-rule}

1. Scope: every record under the union of `--for`, `INDEX.md` files excluded, minus `--omit`.
2. Jev scores each scoped record from its title, description and `--context`. Record bodies are never
   sent.
3. Served: the union of the top 3 by score, every record scoring above 0.2, every record with a literal
   hit, and every record with a semantic hit.
4. `records` is ordered by score descending, then path ascending. `discarded` is every other scoped
   record, in path order.

```json
{
  "id": "20261004T153012Z-a1b2c3",
  "model": "typesafe/jev-1.13-20260917",
  "records": [
    {
      "path": "decisions/api/security/rate-limits/at-the-gateway.md",
      "literal": { "terms": ["rate limit"], "line": 12, "text": "...", "hits": 6 }
    },
    { "path": "decisions/api/security/throttling.md" }
  ],
  "discarded": ["decisions/api/data/queries.md"],
  "omitted": 0
}
```

- A record carries `literal` and/or `semantic` only when that pass hit it. No score is ever output.
- `literal.hits` counts matching lines. A `semantic` hit's `line` and `text` come from qmd's snippet.
- `omitted` counts the records `--omit` removed.
- Every successful search is stored under `.openrecord/.searches/` by its `id`
  ([store-layout.md#searches](store-layout.md#searches)), to be worked through with [`review`](#review).

## `review` {#review}

Works through a stored search. `ID` is a search id; `PATH` a record path in it.

| Code | When |
| --- | --- |
| `search-not-found` | No stored search with that id. |
| `record-not-in-search` | The path was neither served nor discarded by that search. |
| `record-not-opened` | `review mark` on a record never opened. |

### `review open` {#review-open}

```
openrecord review open ID PATH
```

Prints the record's content (not JSON) and marks it opened. A served record prints its snapshot from
search time; a discarded record prints the current file and stays discarded.

### `review mark` {#review-mark}

```
openrecord review mark ID PATH --verdict governs|contradicts|unrelated
```

| Flag | Value |
| --- | --- |
| `--verdict` | `governs`, `contradicts` or `unrelated`. Required. |

- Refuses a record never opened (`record-not-opened`).
- The mark that gives the last served record a verdict completes the search; marking a discarded record
  never does.
- Output: `{"id": "...", "path": "...", "verdict": "governs", "completed_at": null}`.

### `review status` {#review-status}

```
openrecord review status ID
```

```json
{
  "id": "20261004T153012Z-a1b2c3",
  "served": { "decisions/api/security/throttling.md": { "opened": true, "verdict": "governs" } },
  "discarded": { "decisions/api/data/queries.md": { "opened": true, "verdict": "unrelated" } },
  "completed_at": null
}
```

- Read-only. `discarded` lists only discarded records that were reviewed.
- **Exit code:** non-zero while any served record lacks a verdict.

## `diagram` {#diagram}

```
openrecord diagram specs/flow/user-signup.md
```

- Prints raw Mermaid on stdout, not JSON. What each type emits:
  [record-spec.md#diagrams](record-spec.md#diagrams).
- A decision, a `rule` spec or a `quality` spec is a usage error.
- A spec with an `error` finding is refused with its findings, as `validate` reports them.

## `qmd` {#qmd}

qmd is a separate program. These commands report on it, install it and index the project; `search`
executes it.

### `qmd status` {#qmd-status}

```
openrecord qmd status
```

```json
{
  "installed": true,
  "usable": false,
  "path": "/home/me/.local/bin/qmd",
  "version": "qmd 2.5.3",
  "pinned_version": "2.8.3-mate.7",
  "project_index_dir": "/home/me/project/.openrecord/.qmd",
  "trouble": "Error: Could not locate the bindings file.",
  "project": "project",
  "collections_needed": ["..."],
  "sources": { "QMD_EMBED_MODEL": "dotenv", "QMD_OPENAI_API_KEY": "env", "QMD_RERANK_URL": "unset" },
  "note": "on the PATH but it does not run, so every search will fail — reinstall with `openrecord qmd install --force`"
}
```

| Key | Content |
| --- | --- |
| `installed` | qmd is on the `PATH`. |
| `usable` | qmd ran a command that opens its index. |
| `version`, `pinned_version` | The installed version, and the one this build pins. |
| `trouble` | What qmd said when it failed. |
| `project_index_dir` | The project's own index, `.openrecord/.qmd/`. |
| `collections_needed` | One collection per declared component for decisions, one for specs. Absent, with a `note`, when no component is declared. |
| `collections_missing` | Needed collections not registered yet; only when qmd is usable and its collections could be listed. |
| `sources` | Per key, `env`, `dotenv` or `unset`; never the value ([store-layout.md#env](store-layout.md#env)). |
| `note` | The one problem standing between this project and a working search, when there is one. |

### `qmd install` {#qmd-install}

```
openrecord qmd install [--force]
```

| Flag | Value |
| --- | --- |
| `--force` | Install even when a usable qmd is already on the `PATH`. |

| What is there | What `install` does |
| --- | --- |
| Nothing | Installs. |
| A qmd that does not run | Installs. |
| A working qmd, the pinned version | Nothing, and says so. |
| A working qmd, another version | Nothing, and reports the mismatch; `--force` replaces it. |

- Refuses early when npm is absent.
- Installs the pinned release's tarball, streaming the build output to stderr, then prints a JSON
  report on stdout.
- The pinned version is named in the binary and in `scripts/install.sh`; a test fails if they differ.

### `qmd index` {#qmd-index}

```
openrecord qmd index
openrecord qmd index --rebuild
```

| Flag | Value |
| --- | --- |
| `--rebuild` | Delete `.openrecord/.qmd/` and rebuild every collection from scratch. |

- Registers and embeds the project's collections (one per declared component, plus specs) into the
  project's own index under `.openrecord/.qmd/`, never qmd's global one.
- Incremental: adds only collections not yet registered; an existing collection and its model are
  kept. `--rebuild` is the way to change the embedding model.
- Output: `project`, `project_index_dir`, `rebuilt`, `added`, `kept`, `skipped` (`{collection, reason}`),
  `unmanaged`, `embedded`.

## `jev` {#jev}

Jev is the ranking model `search` calls, over OpenRouter.

### `jev status` {#jev-status}

```
openrecord jev status
```

```json
{
  "api_key": true,
  "reachable": true,
  "model": "typesafe/jev-1.13-20260917",
  "endpoint": "...",
  "sources": { "key": "env", "endpoint": "unset" }
}
```

- `api_key`: whether `OPENROUTER_API_KEY` is set; its value is never reported.
- `reachable`: whether the endpoint answered a minimal request. With no key, no request is sent.
- `endpoint` can be overridden with `OPENRECORD_JEV_ENDPOINT`. `sources` reports where the key and the
  override came from.
- `trouble` is present when something failed.
- **Exit code:** non-zero unless the key is present and the endpoint is reachable.
