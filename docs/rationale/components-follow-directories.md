# Why a component follows directories, and general rules live in a root

<!-- summary: Why a component may be an app, a service or a module as long as it follows real directories, and why rules every part stands on go in a root over the whole repository. -->

## Context

A component is the first folder of every decision and what `impact --files` reaches from a file. A
project can be split many ways: apps and services in a monorepo, services in separate repositories,
domain modules in one monolith. The `medicore` fixture mixes all of them (`apps/portal`,
`services/integration`, `modules/billing`, `platform` over `infra`).

## Decision

The binary takes any grouping, because all it needs is directories: a file belongs to the component with
the longest matching path, and `impact --files` lists the records of every component whose path
contains the file. openrecord never proposes names; the shipped guide (`deploy/_shared/components.md`)
asks the person for them and recommends two things:

- **Follow real directories.** A component that follows a theme spread over several folders owns no file
  `impact` can map, so its records never reach the work.
- **Put the rules every part stands on in a `root` over `.`.** Because `impact` lists the records of every
  containing component, a root's records reach the work on any file. On the `shop` fixture, moving
  `platform` (secrets, the outbox, ports and adapters, the gateway) from `src/platform` to `.` put 88 of
  the 101 records that govern its 20 labelled tasks inside `impact`'s reach instead of 71, leaving 13 to
  the search over the whole store (`fixtures/shop/benchmarks/impact/`, the run of 10d9258).

## Consequences

- A rule filed under a narrower component than the code it governs is found only by the search over the
  whole store; that search stays in every design for those, and for contracts owned by another
  component.
- Searching other repositories' components is not supported yet; a component per service is what would
  make it map cleanly when it is.

## Alternatives considered

- **Require one component per app.** Rejected: the binary cannot check it, a monolith split by domain is
  a legitimate layout, and real projects mix layouts.
- **Leave general rules under a component of their own path (`src/platform`).** Rejected: on `shop` it
  kept 17 governing records out of `impact`'s reach for every task outside that folder.
