# Why a component follows a real boundary, never a feature

<!-- summary: Why a component is a part that ships on its own, why a modular monolith is one component with its modules as groups, and why rules every part stands on go in a root over the whole repository. -->

## Context

A component is the first folder of every decision and what `impact --files` reaches from a file: it lists
the records of every component whose directories contain that file, and nothing filed under another one.
So where the lines between components are drawn decides which rules reach a change.

They used to be drawn freely, a module of a monolith included. Both large fixtures were split that way, and
rules that govern a change sat under a neighbouring module. On `shop`, a modular monolith, "an order is
split only when no warehouse has everything" was filed under `orders` and governs a change in `inventory`.
Only a `search` over the whole store could find such a rule, and it missed some.

## Decision

A component follows a **real boundary**: a part that can be changed and shipped on its own, reached by the
rest only through a contract. An app, an API, a service, a whole monolith. The rule is written in one
place, `deploy/_shared/components.md`, which every skill that declares a component reads.

- **A modular monolith is one component**, even when a test keeps its modules behind interfaces: they share
  code, database, process and deployment. Most concerns then belong to the whole application. On `shop`,
  every `structure` and `delivery` decision was in `platform`, and 8 of its 17 `security` ones in
  `accounts`, where they reached no other module. A module is a group below a concern
  (`decisions/<component>/<concern>/<module>/`), for walking the store.
- **What crosses a boundary is a contract**, written as a spec that names both components.
- **With several components, rules every part stands on go in a `root` over `.`**, so they reach the work on
  any file.
- **A component follows directories**, so a file maps to it.

Measured on the labelled tasks of both fixtures, before and after rebuilding them with this rule
(2026-12-15):

| Fixture | Governing rules | Out of `impact`'s reach, by feature | With real boundaries |
| --- | --- | --- | --- |
| `shop` (20 tasks) | 101 | 13 | 0 |
| `medicore` (12 tasks) | 98 | 25 | 3 |

The three left are about the line between `medicore`'s backend and its integration service.

## Consequences

- Designing a task no longer needs a `search` over the whole store ([runs](runs.md)).
- The scope of a task grows to the whole application: from 47 to 199 records on `shop`, from 99 to 469 on
  `medicore`. The filter model absorbs it ([measured](a-filter-model-in-impact.md#consequences)).
- A project whose components still follow features loses, at design time, the rules filed under another
  one. Nothing detects it.
- Searching other repositories' components is not supported yet; a component per service is what would
  make it map cleanly when it is.

## Alternatives considered

- **Let a component be a module of one app.** The rule until 2026-12-15. Rejected for the numbers above.
- **Follow the relations between records to reach neighbouring components.** Rejected: on `shop` each
  component is linked to 5 to 7 of the other 8, so it brings in 176 of 211 records and still covers only 68%.
- **Let the binary warn when a component looks like a feature**, for example when two share a `go.mod` or a
  `package.json`. Rejected: it ties the binary to every language and package manager, and it is wrong for
  a monorepo with one manifest and several services.
- **Leave general rules under a component of their own path (`src/platform`).** Rejected: on `shop`, split
  by feature, it kept 17 governing records out of `impact`'s reach for every task outside that folder.
