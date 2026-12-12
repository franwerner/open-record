# Decision record

<!-- summary: File format of a decision record: what was chosen and why. -->

The file format of a decision record: what was chosen and why. Capability specs are in
[record-spec.md](record-spec.md). Why there are two kinds:
[`../rationale/two-kinds-of-record.md`](../rationale/two-kinds-of-record.md).

## Where it lives {#where-it-lives}

```
.openrecord/decisions/<component>/<concern>/[<subgroup>/]<record>.md
```

| Axis | Values | Source |
| --- | --- | --- |
| `component` | A component id (`api`, `ui`, `cli`, `root`...). | Declared in `components.json`; [`component add`](cli-store.md#component-add) creates `decisions/<id>/`. A folder under `decisions/` with no declared component is `orphan-component-folder`. |
| `concern` | A concern name (`structure`, `runtime`, `data`, `security`...). | From the catalogue ([`concerns`](cli-store.md#concerns)) or any other name; created with [`level add`](cli-store.md#level-add). |
| `subgroup` | Optional, any name. | Created with `level add` and its own `--title`/`--description`. **One level only.** |

- The axes are carried by the path, never by a frontmatter field.
- A decision belongs to exactly one component. The same conclusion in two components is two records.
- `root` is a conventional component name, with no special behaviour.
- A concern holding many loose records is the warning `concern-too-flat`.

## Frontmatter {#frontmatter}

```yaml
---
title: pgx as the database driver
description: Database access uses pgx directly, without an ORM.
status: accepted
serves:
  - specs/flow/upload-file.md
depends-on:
  - decisions/api/data/postgres.md
body-hash: 50d858e0985ecc7f60418aaf0cc5ab587f42c2570a884095a9e8ccacd0f6545c
---
```

| Field | Required | Value | Written with |
| --- | --- | --- | --- |
| `title` | yes | The record's title. The body has no `# H1`. | `--title` |
| `description` | yes | The decision itself, in one line. | `--description` |
| `status` | yes | `accepted` (default) or `pending`. No other value. | `--status` |
| `serves` | no | List of spec paths, no `#anchor`. | `--serves` |
| `depends-on` | no | List of decision paths, no `#anchor`. | `--depends-on` |
| `body-hash` | yes | Stamped by the binary; always last. | never by hand |

Absent or malformed frontmatter is `invalid-frontmatter`. A decision never carries `initiated-by`
(`initiated-by-forbidden`) or `qualifies` (`qualifies-not-quality`).

### `body-hash` {#body-hash}

- SHA-256 of the body only (never the frontmatter), hex-encoded.
- [`record write`](cli-store.md#record-write) stamps it; [`record edit`](cli-store.md#record-edit)
  re-stamps it on every edit, including frontmatter-only edits.
- Before writing over an existing file, both commands refuse with `body-hash-mismatch`, file untouched,
  when the body on disk no longer matches its stamped hash.
- [`validate`](cli-store.md#validate) reports `body-hash-missing` and `body-hash-mismatch`.
- Identical on capability specs. JSON files use the same mechanism as `hash`:
  [store-layout.md#hash](store-layout.md#hash).

### Relations: `serves` and `depends-on` {#relations}

- **`serves`**: the spec (functional or `quality`) this decision exists because of.
- **`depends-on`**: another decision this one only makes sense while that one stays `accepted`.
- Both are whole-file paths, on decisions only, and may cross components and concerns.
- The inverses are computed, never written: `record write`/`record edit` report a decision's
  `dependents` (direct and transitive) and a spec's `served_by`; [`impact`](cli-find.md#impact) reports
  both directions.

Validated by `record write`, `record edit` and `validate`:

| Situation | Code |
| --- | --- |
| `serves` names a record that does not exist | `serves-not-found` |
| `serves` names something other than a spec | `serves-not-spec` |
| `depends-on` names a record that does not exist | `depends-on-not-found` |
| `depends-on` names something other than a decision | `depends-on-not-decision` |
| `depends-on` names a `pending` decision | `depends-on-pending` |
| `depends-on` edges form a cycle, direct or transitive | `depends-on-cycle` |

A decision with no `serves` is never flagged.

## Body {#body}

Exactly four `##` sections, all required. A missing one is `missing-section`; any other `##` heading is
`unexpected-section`.

| Section | Holds |
| --- | --- |
| `## Context` | The situation that forced a choice. |
| `## Decision` | The choice, developed. |
| `## Alternatives` | What was rejected, and why. |
| `## Consequences` | The cost accepted with the choice. |

[`verification <concern>/<topic>`](cli-store.md#verification) prints what a decision on that topic
needs to say to be verifiable.

A deliberate absence ("we looked, nothing applies") is a normal record with `status: accepted`.

### No internal anchors {#no-internal-anchors}

A decision has no anchors. A reference to it is the file path with no `#`:

```
decisions/api/structure/layers.md
```

## Mentioning an actor: `@actor:<id>` {#actors}

Any record, decision or spec, may mention an actor declared in `actors.json` anywhere in its body:

```markdown
## Decision
Permissions are checked in a middleware before every handler. @actor:administrator carries a role of
its own; @actor:support can read but never change another user's data.
```

- Pattern: `@` at the start of a line or right after whitespace or an opening bracket or quote, then
  `actor:` and an id of lowercase letters, digits and hyphens. A trailing `:` is not part of the id; an
  email address never matches.
- `@actor:<id>` naming an undeclared actor: `actor-mention-unknown` (error).
- A declared actor's id (a hyphen also matching a space) or alias written without `@actor:`:
  `unmarked-actor-mention` (warning).
- [`actor remove`](cli-store.md#actor-remove) refuses while any mention remains.
- `initiated-by` (specs only): [record-spec.md#initiated-by](record-spec.md#initiated-by).

## Annotations: `@record:<path>[#<anchor>]` {#annotations}

A comment in a test, a linter rule, a configuration file or a script that names the record it verifies.

```
@record:<path>[#<anchor>]
```

```go
// @record:specs/flow/upload-file.md#file-too-large
func TestUpload_RejectsLargeFiles(t *testing.T) { ... }
```

```yaml
# @record:decisions/api/structure/layers.md
deps:
  domain:
    mayDependOn: []
```

- `<path>` is the record's path inside the store. `<anchor>` is a spec anchor
  ([record-spec.md#anchors](record-spec.md#anchors)); optional on any spec, never valid on a decision.
- Recognised inside any comment syntax: the binary scans every file's text for the literal `@record:`.
  On `# @record:x.md#a`, the first `#` is the comment marker and the second separates the anchor.

### Files scanned {#annotation-scope}

- In a git repository: every file `git ls-files --cached --others --exclude-standard` lists. Outside
  git, or without `git`, a filesystem walk that skips `.git/`, `node_modules/` and `vendor/`.
- Never scanned: anything under `.openrecord/`, any `*.md` file, binary files, files above a size cap.

### Validation {#annotation-codes}

| Situation | Code |
| --- | --- |
| `@record:<path>` names no record | `annotation-record-not-found` |
| `@record:<path>#<anchor>` names an anchor the record does not have | `annotation-anchor-not-found` |

- Both are errors, reported at the annotating `file:line`.
- `validate` reports every broken annotation; `validate --for <coordinate>` only those whose target is
  inside the coordinate.
- A scenario with no annotation is never a finding. [`impact`](cli-find.md#impact) reports it as an
  empty list.
- [`run task done`](cli-run.md#run-task-done) refuses with `task-coverage-lost` when a scenario loses
  its last annotation.

Why a comment: [`../rationale/annotations-are-comments.md`](../rationale/annotations-are-comments.md).
