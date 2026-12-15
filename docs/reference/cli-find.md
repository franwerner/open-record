# CLI: finding what governs a change

<!-- summary: Exact reference for `impact`, `search`, `review`, `diagram`, `jev` and `embeddings`. -->

`impact`, `search`, `review`, `diagram`, `jev`, `embeddings`. Global rules (output, exit codes,
`--repo`): [README.md](README.md#principles). Coordinates: [cli-store.md#coordinates](cli-store.md#coordinates).

## `impact` {#impact}

```
openrecord impact PATH [--only SECTIONS]
openrecord impact --files FILE... [--only SECTIONS]
openrecord impact --files FILE... --context TEXT --question TEXT... [--literal TERM]... [--only SECTIONS]
openrecord impact --files FILE... --for-review --context TEXT [--question TEXT]...
```

| Argument / flag | Value |
| --- | --- |
| `PATH` | A record path inside the store. Record mode. |
| `--files` | One or more repository files. Files mode. Every argument after it up to the next flag is a file; the flag may also be repeated or comma-separated. Exclusive with `PATH`. |
| `--only` | Comma-separated section names to keep. The identity key (`record` or `files`) always stays. A name that is not a section of the mode is a usage error. |
| `--context` | Files mode only. The task, in one line: with `--question`, Jev scores the records found against it, as in [`search`](#search); with `--for-review`, the reviewer judges them against it. |
| `--question` | Files mode only. A question to the embedded records found, as in [`search`](#search). Repeatable: 1 to 10 non-blank values, never split on commas. Needs `--context`. With `--for-review`, optional (at most 10) and passed to the reviewer as what the change touches. |
| `--for-review` | Files mode only, with `--context`. Has a session of its own review every record found against the task, and hands over those that matter, ready to read: [For review](#impact-for-review). Refuses `--literal` and `--only`. |
| `--literal` | Files mode only, with `--context` and `--question`. A literal term, matched verbatim in the records found. Optional, repeatable, at most 10, never split on commas. |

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

### Ranked against a task {#impact-ranked}

```
openrecord impact --files src/api/handlers/upload.go \
  --context "raise the upload size limit to 100MB" \
  --question "how large may an uploaded file be" \
  --question "where is the upload size checked"
```

With `--context` and `--question`, files mode ranks the records its output names — and only those —
exactly as [`search`](#search) ranks its scope: the literal scan, the embeddings pass over their
sections and scenarios, Jev over their titles and descriptions, and the same serving rule. The output
keeps `files`, `decisions` and `specs` unchanged and adds, before `id`:

| Key | Content |
| --- | --- |
| `model` | The Jev model that scored them. |
| `served` | The records served, in [`search`](#search)'s record shape, each with its `part`. |
| `discarded` | Every other record the output names, in path order. |
| `id` | The ranking's id, stored as a search ([store-layout.md#searches](store-layout.md#searches)) with the files under `inputs.files`: [`review mark`](#review) takes it. |

Inside a Claude Code session the ranking grants nothing when it runs, as a search: its review does
([`review mark`](#review-mark)), and never every record the output names. When the files name no
record, `served` and `discarded` are empty, nothing is sent to either model, nothing is stored and there
is no `id`. A missing key fails as `search` does (`embeddings-unavailable`, `jev-unavailable`) before
`impact` validates the store. Giving any of `--context`, `--question` or `--literal` asks for the
ranking: in record mode, with `--context` missing or blank, with no non-blank `--question`, or with
more than 10 `--question` values or `--literal` terms it is a usage error, never a quiet unranked query.
`--semantic`, which `--question` replaced, is an unknown flag. Without them, `impact` sends nothing anywhere.

### For review {#impact-for-review}

```
openrecord impact --files src/payments/webhooks/disputes.go --for-review \
  --context "Record the outcome of each chargeback the processor reports and block refunding those funds again" \
  --question "how a payment's state changes are recorded"
```

```json
{
  "files": { "src/payments/webhooks/disputes.go": ["shop"] },
  "records": [
    { "path": "decisions/shop/data/payments/payment-events-append-only.md",
      "title": "Payment events are append-only",
      "description": "Every payment state change is a new event row; rows are never updated.",
      "group": "governs",
      "note": "Insert a dispute event row; never update the payment's earlier events" }
  ],
  "discarded": 168,
  "model": "claude-sonnet-5-5",
  "id": "20261215T062654Z-277fe9"
}
```

The records considered are every record files mode names for the files — every decision of every
component containing one, `root` included, and the specs naming or qualifying them — with no count
limit. A [reviewer](../GLOSSARY.md) reads them against the task (`--context`, the files, every
`--question`): a Claude Code session the command opens and closes (`claude -p`, model
`claude-sonnet-5-5`), with no tools, MCP servers, settings, hooks, memory files or history, in an empty
temporary directory. In three turns it discards the records clearly unrelated, judges the rest from their
path, title and description, and judges what is left again from the full text
([why](../rationale/a-reviewer-session-in-impact.md)).

| Key | Content |
| --- | --- |
| `files` | Each requested path → every component containing it, as in [files mode](#impact-files-mode). |
| `records` | The records handed over, in path order: `path`, `title`, `description`, `group` and `note`. |
| `group` | `governs`: the code of the change must comply with it. `related`: worth reading, but the reviewer found nothing in the code decided by it. |
| `note` | One line, the reviewer's: what would be written differently because of the record. Usually starts with `none` on a `related` one. |
| `discarded` | How many records were left out, in any of the three turns. |
| `model` | The reviewer's model. Absent when the files name no record. |
| `id` | The review's id, stored as a search ([store-layout.md#searches](store-layout.md#searches)). Absent when the files name no record. |

The review is complete when the command returns: each record handed over is stored with its group as
verdict and its note as reason, and inside a Claude Code session all of them are granted to the session
that ran the command. [`review mark`](#review-mark) can still change a verdict: marking one `unrelated`
takes the read back. When the files name no record, `records` is empty, no session is opened and nothing
is stored.

It needs `claude` in `PATH`, logged in, and the network; no key. Since no settings are read, a login that
comes from them (`apiKeyHelper`, or variables set in `env`) does not reach it. It takes about a minute, longer on a large
scope; each turn is given five minutes and the whole review nine. Interrupting the command ends the
session too, and stores nothing. A turn whose answer is not the JSON asked for, or does not judge
every record exactly once, is asked once more. Without `claude`, when the session fails (an expired login,
a usage limit), does not answer in time, or answers wrong twice, it fails with `reviewer-unavailable`,
prints nothing and stores nothing. Without `--context`, or with `--literal`, `--only` or a record path, it
is a usage error. Under the guard's OS sandbox it must run on its own, as `search` does
([cli-claude-code.md#protect](cli-claude-code.md#protect)).

### `--only` {#impact-only}

```
openrecord impact specs/flow/sign-up.md --only verified_by,annotated_in
openrecord impact --files src/api/handlers/upload.go --only specs
```

### Inside a Claude Code session {#impact-session}

Outside `--for-review`, `impact` grants nothing when it runs, in a session or outside one: an unranked query (no
`--context`), for a record or for `--files`, only lists, writes nothing and carries no `id`; a ranked
one grants through its review, and one `--for-review` grants what it hands over. Reading a record it lists takes a
[`search`](#search) or a ranked `impact --files` that serves it and a [`review mark`](#review-mark) of
`governs` or `contradicts` ([guard read rule](cli-claude-code.md#run-guard-action)). An older build
stored an unranked query inside a session as a grant of every record it named, with source `impact`,
and its output gained an `id`; those grant files still on disk are honoured
([store-layout.md#grants](store-layout.md#grants)).

### Exit codes {#impact-exit-codes}

| Exit | Meaning |
| --- | --- |
| `0` | The neighbourhood was built, possibly with warnings. |
| `1` | An `error` in the store, invalid arguments (a bad `--only` name, `--files` with a record path, neither given, `--for-review` without `--context`), or `reviewer-unavailable`. |
| `2` | Record mode: the argument is not a record (`record-not-found`). |

## `search` {#search}

```
openrecord search [--for COORDINATE]... --literal TERM... --question TEXT... --context TEXT [--omit PATH]
```

```
openrecord search --literal "rate limit" \
  --question "how is a request limit applied" \
  --question "who decides when a client is blocked" \
  --context "adding a per-user rate limit to the signup endpoint"

openrecord search --for decisions/api --for decisions/cli \
  --literal "rate limit" --question "how are requests limited" --context "..." \
  --omit decisions/api/security/rate-limits/at-the-gateway.md
```

| Flag | Value |
| --- | --- |
| `--for` | A coordinate. Optional, repeatable; the scope is the union. None (or only blank values) is the whole store. |
| `--literal` | A literal term, matched verbatim. Required, repeatable: 1 to 10 non-blank terms, never split on commas. |
| `--question` | A question to the embedded store, compared with every scoped record. Required, repeatable: 1 to 10 non-blank values, never split on commas. Each record is ranked by its best match across all of them. |
| `--context` | The task, in one line, that Jev scores every record against. Required, one value. |
| `--omit` | A scoped record path to exclude. Repeatable, one path each, never split on commas. |

`--for` is **optional**. Without it, or with only blank values, the scope is the whole store: every spec
and every component's decisions, and the stored search records `"for": []`. `specs` is every spec, and a
bare `decisions` is every component's decisions. A coordinate that names nothing in the store is
refused with `invalid-coordinate`. No positional argument is accepted. Why the whole store is the
default: [`../rationale/search-needs-embeddings-and-jev.md#whole-store`](../rationale/search-needs-embeddings-and-jev.md#whole-store).

**Requirements.** `OPENROUTER_API_KEY` is required, for both models search calls over the network:
the embeddings model for the meaning pass and Jev for ranking. There is no degraded mode. Each of these
fails the whole command before anything is served or stored, naming the fix:

| Situation | Code | Fix |
| --- | --- | --- |
| `OPENROUTER_API_KEY` unset or empty, or the embeddings request fails | `embeddings-unavailable` | set the key; [`embeddings status`](#embeddings-status) |
| The Jev request fails | `jev-unavailable` | [`jev status`](#jev-status) |

When the embeddings or the Jev request gets no answer at all (a connection that fails, not an HTTP status,
a malformed body or a short answer), the message ends with a hint: under the guard the cause may be the OS sandbox, which has no network and keeps any call piped or chained with other
commands (`|`, `;`, `&&`, a redirect, `$(...)`); run the `openrecord` command on its own
([cli-claude-code.md#protect](cli-claude-code.md#protect)). A ranked `impact --files` fails the same
way. The meaning pass runs before Jev is asked, so a missing key or a failed embeddings request sends nothing
to Jev. Why both are required:
[`../rationale/search-needs-embeddings-and-jev.md`](../rationale/search-needs-embeddings-and-jev.md).

### Serving rule {#search-serving-rule}

1. Scope: every record under the union of `--for` (the whole store without it), `INDEX.md` files
   excluded, minus `--omit`.
2. Meaning pass: every scoped record is cut into chunks — its title and description, each `##` section,
   and each `### Scenario:` of a spec, frontmatter never included — and the chunks and every
   `--question` are embedded together, in one call to the embeddings client (which sends what its cache
   lacks in batches). Each chunk is scored against the question it is closest
   to, and each record by its best chunk; the top 10 records are its semantic hits, however many
   questions were asked.
   There is no minimum similarity, so in a scope of 10 records or fewer every record is a semantic hit
   and is served. A record whose frontmatter does not parse has no chunks and no hit; `validate`
   reports it.
3. Jev scores each scoped record from its title, description and `--context`. Record bodies are never
   sent to Jev; they go only to the embeddings model, in step 2.
4. Served: the union of the top 3 by score, every record scoring above 0.5, every record with a literal
   hit, and every record with a semantic hit.
5. `records` is ordered by score descending, then path ascending. `discarded` is every other scoped
   record, in path order.

```json
{
  "id": "20261004T153012Z-a1b2c3",
  "model": "typesafe/jev-1.13-20260917",
  "records": [
    {
      "path": "decisions/api/security/rate-limits/at-the-gateway.md",
      "literal": { "terms": ["rate limit"], "line": 12, "text": "...", "hits": 6 },
      "semantic": { "line": 1, "text": "Rate limiting is applied at the gateway" },
      "part": { "line": 1, "text": "Rate limiting is applied at the gateway\nRequest limits are applied at the gateway..." }
    },
    {
      "path": "decisions/api/security/throttling.md",
      "part": { "line": 14, "text": "## Decision\n\nThrottled clients receive 429 with Retry-After..." }
    }
  ],
  "discarded": ["decisions/api/data/queries.md"],
  "omitted": 0
}
```

- A record carries `literal` and/or `semantic` only when that pass hit it. No score is ever output.
- Every served record carries `part`: its chunk closest to whichever `--question` it matches best,
  whatever served it — a semantic
  hit, Jev's score alone or a literal hit alone. `line` is the line of the file the chunk starts at and
  `text` the whole chunk: the title and description (joined by a newline), a `##` section or a
  `### Scenario:`. It comes from the meaning pass's own vectors, so it costs no extra request. It is
  what the agent decides from; a record it has to change is read from its file,
  `.openrecord/<path>`. A record whose frontmatter does not parse has no chunks and no `part`.
- `literal.hits` counts matching lines. A `semantic` hit's `line` is the line of the file its best chunk
  starts at (1 for the title and description), and `text` that chunk's first line: the title, a `##`
  heading or a `### Scenario:` line.
- Vectors are cached in the main checkout's `.openrecord/.embeddings/`
  ([store-layout.md#embeddings](store-layout.md#embeddings)), so a chunk that has not changed is never
  embedded twice, from any worktree.
- `omitted` counts the records `--omit` removed.
- Every successful search is stored under `.openrecord/.searches/` by its `id`
  ([store-layout.md#searches](store-layout.md#searches)), to be worked through with [`review`](#review).
- Inside a Claude Code session (`CLAUDE_CODE_SESSION_ID` set) the stored search keeps the session. Running
  it grants nothing: a served record is granted to that session only once
  [`review mark`](#review-mark) marks it `governs` or `contradicts`
  ([store-layout.md#grants](store-layout.md#grants)).

## `review` {#review}

Works through a stored search. `ID` is a search id; `PATH` a record path in it.

| Code | When |
| --- | --- |
| `search-not-found` | No stored search with that id. |
| `record-not-in-search` | The path was neither served nor discarded by that search. |
| `usage` | `review mark` given no path, more than one path, no `--verdict` or one outside the three, or no one-line `--reason`. Nothing is stored. |

There is no command that prints a record: each served record's [`part`](#search-serving-rule) is what a
verdict is given from, and a record's file, `.openrecord/<path>`, is read directly when it has to change.

### `review mark` {#review-mark}

```
openrecord review mark ID PATH --verdict governs|contradicts|unrelated --reason "<one line>"
```

| Flag | Value |
| --- | --- |
| `--verdict` | `governs`, `contradicts` or `unrelated`. Required. |
| `--reason` | One line: why the record governs or contradicts the change, or why it is unrelated. Required. |

- Marks one record per call: exactly one `PATH`, before or after the flags; a second path is a `usage`
  failure.
- Marks a served or a discarded record; nothing has to be read or opened first.
- `--reason` is stored with surrounding spaces trimmed, next to the verdict
  ([store-layout.md#searches](store-layout.md#searches)). A missing, empty or blank reason, or one with
  a line break, is a `usage` failure. The binary checks that a reason is there and is one line, never
  what it says ([why](../rationale/reads-go-through-openrecord.md#every-verdict-says-why)).
- A refused mark writes nothing: neither the stored search nor the session's grant changes.
- Marking a record again replaces both its verdict and its reason.
- Marks of one search that run at the same time apply one after the other: each waits for the search's
  lock (`<id>.lock`, [store-layout.md#searches](store-layout.md#searches)), so no verdict is lost and
  the session's grant always matches the verdicts stored.
- The mark that gives the last served record a verdict completes the search; marking a discarded record
  never does.
- When the search was run inside a Claude Code session (its stored `session`), every mark rewrites that
  session's grant for the search (source `review`, the search's id,
  [store-layout.md#grants](store-layout.md#grants)): the served records whose verdict is now `governs`
  or `contradicts`. So marking a served record either one lets that session read it, and marking it
  `unrelated` again takes the read back. A discarded record is never granted, whatever its verdict; a
  search with no session grants nothing.
- Output: `{"id": "...", "path": "...", "verdict": "governs", "reason": "...", "completed_at": null}`.

### `review status` {#review-status}

```
openrecord review status ID
```

```json
{
  "id": "20261004T153012Z-a1b2c3",
  "served": {
    "decisions/api/security/rate-limits/at-the-gateway.md": {},
    "decisions/api/security/throttling.md": {
      "verdict": "governs",
      "reason": "sets the per-user limit the signup endpoint must follow"
    }
  },
  "discarded": {
    "decisions/api/data/queries.md": { "verdict": "unrelated", "reason": "about query batching, not limits" }
  },
  "completed_at": null
}
```

- Read-only. A served record with no verdict yet is `{}`. Each verdict shows the `reason` given with it.
  `discarded` lists only discarded records that were marked.
- A search stored before reasons existed still loads and is marked as any other; its earlier verdicts
  show no `reason`.
- A search stored by an older build, whose entries carry `content` or `opened_at`, still loads; those
  fields are ignored, and dropped the next time the search is marked.
- **Exit code:** non-zero while any served record lacks a verdict.

## `diagram` {#diagram}

```
openrecord diagram specs/flow/user-signup.md
```

- Prints raw Mermaid on stdout, not JSON. What each type emits:
  [record-spec.md#diagrams](record-spec.md#diagrams).
- A decision, a `rule` spec or a `quality` spec is a usage error.
- A spec with an `error` finding is refused with its findings, as `validate` reports them.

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

## `embeddings` {#embeddings}

The embeddings model `search` uses for its meaning pass, over OpenRouter: `openai/text-embedding-3-small`,
pinned by the binary.

### `embeddings status` {#embeddings-status}

```
openrecord embeddings status
```

```json
{
  "api_key": true,
  "reachable": true,
  "model": "openai/text-embedding-3-small",
  "endpoint": "https://openrouter.ai/api/v1/embeddings",
  "cache_dir": "/home/me/project/.openrecord/.embeddings",
  "cached_vectors": 412,
  "sources": { "key": "env", "endpoint": "unset" }
}
```

- `api_key`: whether `OPENROUTER_API_KEY` is set; its value is never reported.
- `reachable`: whether the endpoint answered a minimal request. With no key, no request is sent.
- `endpoint` can be overridden with `OPENRECORD_EMBEDDINGS_ENDPOINT`, under the same rule as
  `OPENRECORD_JEV_ENDPOINT`. `sources` reports where the key and the override came from: `env`,
  `dotenv` or `unset`.
- `cache_dir` is the main checkout's vector cache, and `cached_vectors` how many vectors it holds.
- `trouble` is present when something failed.
- **Exit code:** non-zero unless the key is present and the endpoint is reachable.
