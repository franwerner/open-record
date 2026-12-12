# Capability spec

<!-- summary: File format of a capability spec: what the system does, as a user would notice it. -->

The file format of a capability spec: what the system does, as a user would notice it. Decision records
are in [record-decision.md](record-decision.md). Why there are two kinds:
[`../rationale/two-kinds-of-record.md`](../rationale/two-kinds-of-record.md).

## Where it lives {#where-it-lives}

```
.openrecord/specs/<type>/[<subgroup>/]<capability>.md
```

| Axis | Values | Source |
| --- | --- | --- |
| `type` | One of the five types below. | Fixed set. The folder is created with [`level add specs/<type>`](cli-store.md#level-add). |
| `subgroup` | Optional, any name (`flow/checkout/`, `lifecycle/orders/`). | Created with `level add` and its own `--title`/`--description`. **One level only.** |

There is no component folder and no concern folder under `specs/`. A spec names its components in its
frontmatter.

## The five types {#types}

| Type | Holds | Functional |
| --- | --- | --- |
| `flow` | An operation an actor starts; the system responds. | yes |
| `rule` | A cross-cutting rule with no flow of its own. | yes |
| `lifecycle` | An entity's state machine: its states and what moves between them. | yes |
| `process` | Reactive or background work started by an event, not an actor. | yes |
| `quality` | A quality attribute of behaviour the other types describe: a percentile, a load or a window. | no |

## Frontmatter {#frontmatter}

```yaml
---
title: User signup
description: A visitor registers with email and password; the account stays pending until they verify the email.
status: accepted
components: [api, ui]
initiated-by: [visitor]
body-hash: 50d858e0985ecc7f60418aaf0cc5ab587f42c2570a884095a9e8ccacd0f6545c
---
```

| Field | On | Value | Written with |
| --- | --- | --- | --- |
| `title` | every type | The spec's title. | `--title` |
| `description` | every type | The behaviour, in one line. | `--description` |
| `status` | every type | `accepted` (default) or `pending`. | `--status` |
| `components` | every type, required | Declared component ids this capability reaches. | `--components` |
| `qualifies` | `quality` only, optional | Functional spec paths, each optionally `#anchor`. | `--qualifies` |
| `initiated-by` | `flow` and `process`, required | Actor ids from `actors.json`. | `--initiated-by` |
| `body-hash` | every type | Stamped by the binary; always last. Same as on decisions: [record-decision.md#body-hash](record-decision.md#body-hash). | never by hand |

`title`, `description` and `status` behave as on a decision:
[record-decision.md#frontmatter](record-decision.md#frontmatter). A spec never carries `serves` or
`depends-on`.

### `components` {#components}

| Situation | Code |
| --- | --- |
| No components | `empty-components` |
| A component not declared in `components.json` | `undeclared-component` |

### `qualifies` {#qualifies}

```yaml
qualifies: [specs/flow/upload-file.md#successful-upload]
```

Omitted when the attribute is a global property of the system (availability, accessibility of the whole
interface).

| Situation | Code |
| --- | --- |
| The target spec does not exist | `qualifies-not-found` |
| The anchor is not among the target's anchors | `qualifies-anchor-not-found` |
| The target is itself a `quality` spec | `qualifies-not-functional` |
| `qualifies` on a spec that is not `quality` | `qualifies-not-quality` |

### `initiated-by` {#initiated-by}

```yaml
initiated-by: [visitor, administrator]   # flow: human actors
initiated-by: [payment-provider]         # process: external-system or time actors
```

| Situation | Code |
| --- | --- |
| A `flow` or `process` with no `initiated-by` | `initiated-by-missing` |
| `initiated-by` on `lifecycle`, `rule`, `quality` or a decision | `initiated-by-forbidden` |
| The same actor listed twice | `initiated-by-duplicate` |
| An id not declared in `actors.json` | `initiated-by-unknown-actor` |
| A non-`human` actor on a `flow`, or a `human` actor on a `process` | `initiated-by-wrong-kind` |
| An `initiated-by` actor never written as `@actor:<id>` in the body | `initiated-by-not-mentioned` |
| `actors.json` does not exist when something needs it | `actors-undeclared` |

Mention syntax: [record-decision.md#actors](record-decision.md#actors).

## Body {#body}

Every type has the core sections; each type adds its own. A missing required section is
`missing-section`; any other `##` heading is `unexpected-section`. A section that does not apply is
omitted, never left empty.

| Type | Required | Optional |
| --- | --- | --- |
| every type | `## Purpose` · `## Scenarios` | — |
| `flow` | `## Main flow` | `## Branches` · `## Edge cases` · `## Errors facing the actor` |
| `rule` | — | `## Rule` |
| `lifecycle` | `## States and transitions` | — |
| `process` | `## Trigger` · `## Main flow` | `## Edge cases` |
| `quality` | — | — |

### Section shapes {#section-shapes}

| Section | Shape |
| --- | --- |
| `## Purpose` | One or two lines: what the capability achieves and for whom. |
| `## Scenarios` | `### Scenario: <name>` blocks, below. |
| `## Main flow` | Numbered steps, `1. <step>`. Each step is one observable action. |
| `## Branches` | `- **[<step>] <condition>** → <outcome>`. `<step>` must be a step of `## Main flow` (`branch-anchor-not-found`). |
| `## Edge cases` | Limit situations and what the system does in each. |
| `## Errors facing the actor` | What the actor receives on each failure. |
| `## Rule` | The invariant, with concrete values. |
| `## States and transitions` | One transition per line: `- <state> → <state> (<what triggers it>)`; `->` is accepted for `→`. A state with no way in is `unreachable-state`, with no way out `dead-end-state` (both warnings). |
| `## Trigger` | The event that starts the process. |

### Scenarios {#scenarios}

```markdown
### Scenario: <name>

- **GIVEN** <initial state>
- **WHEN** <action>
- **THEN** <expected observable outcome>
```

A scenario missing `GIVEN`, `WHEN` or `THEN` is `malformed-scenario`.

## The `quality` type {#the-quality-type}

A `quality` spec has only `## Purpose` and `## Scenarios`. Each scenario adds a required `MEASURE`
line and any number of `VERIFIED-IN` lines:

```markdown
### Scenario: <name>

- **GIVEN** <initial state>
- **WHEN** <action>
- **THEN** <expected observable outcome>
- **MEASURE** <the percentile, load or window that gives THEN a sense>
- **VERIFIED-IN** <value> — <where to look>
```

A `quality` scenario missing `MEASURE` is `malformed-scenario`.

### `VERIFIED-IN` {#VERIFIED-IN}

Optional and repeatable, after `MEASURE`, on `quality` scenarios only. Declares how the scenario is
meant to be verified outside the repository.

| Value | When | Examples |
| --- | --- | --- |
| `pre-release` | Before the change reaches users, automatically | A nightly load test, Lighthouse on every PR, chaos testing in staging |
| `production` | Against the real system with real users | An SLO dashboard, a field metric |
| `manual` | A person, by hand | A usability test, a screen-reader review |

- The text after the em dash says where to look. The binary never reads or follows it.
- A value outside the three: `verified-in-invalid`.
- `VERIFIED-IN` on a scenario outside a `quality` spec: `verified-in-not-quality`.

A `quality` scenario with none of the following gets the warning `quality-unverified`:

| Source | Covers the scenario when |
| --- | --- |
| A `VERIFIED-IN` line | The scenario carries one. |
| A check's `enforces` ([checks.json](store-layout.md#checks-json)) | The check names this `quality` spec whole, or a group containing it. |
| A sandbox's `approximates` ([sandbox.json](store-layout.md#sandbox-json)) | The sandbox names `specs/quality/<name>.md#<anchor>` for this scenario. |

[`verification <attribute>`](cli-store.md#verification) prints what a scenario for that attribute needs
to say and which value it typically takes. Why `approximates` never certifies a threshold:
[`../rationale/checks-and-sandbox-registries.md`](../rationale/checks-and-sandbox-registries.md).

## Anchors {#anchors}

Every `### Scenario: <name>` has an anchor. A `lifecycle` also anchors every transition in
`## States and transitions`. Nothing else in a spec is anchorable.

**Slug rule**, applied to the scenario name:

1. Lowercase.
2. Strip accents and diacritics by Unicode decomposition (á→a, ñ→n, ü→u). A letter with no
   decomposition (`ß`, `ø`, `ł`) is kept.
3. Turn every character that is not a letter or digit into a hyphen.
4. Collapse repeated hyphens, and trim hyphens at both ends.

```markdown
### Scenario: Archivo muy grande (más de 50 MB)
```

anchors as `archivo-muy-grande-mas-de-50-mb`, referenced as
`specs/flow/subir-archivo.md#archivo-muy-grande-mas-de-50-mb`.

A transition anchors as `<source>-to-<target>`, each side slugged the same way; the parenthesised note is
not part of it:

```markdown
## States and transitions
- pending → paid (the payment is confirmed)
```

anchors as `pending-to-paid`, referenced as `specs/lifecycle/order.md#pending-to-paid`.

- Anchors are never stored; every consumer recomputes them.
- Scenarios and transitions share one namespace per record. Two that produce the same anchor:
  `duplicate-anchor`.
- A name with no letters or digits: `empty-anchor`.
- [`record write`](cli-store.md#record-write) and [`record edit`](cli-store.md#record-edit) report a
  spec's anchors in document order.
- A decision has no anchors: [record-decision.md#no-internal-anchors](record-decision.md#no-internal-anchors).

## Diagrams {#diagrams}

[`diagram <spec>`](cli-find.md#diagram) renders a spec as Mermaid on stdout. Nothing is written into the
record.

| Type | Emits |
| --- | --- |
| `flow` | `flowchart`: numbered steps as nodes, branches as decision points |
| `process` | `flowchart`, starting from the trigger |
| `lifecycle` | `stateDiagram-v2` |
| `rule` | Nothing; the command fails with a message |
| `quality` | Nothing; the command fails with a message |
