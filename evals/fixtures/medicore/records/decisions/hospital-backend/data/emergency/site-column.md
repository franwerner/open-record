title: One emergency schema with a site column
description: All four EDs share one schema; every row carries its hospital, and the board is always filtered to the user's hospital.
serves: specs/flow/emergency/view-ed-tracking-board.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

Four hospitals run EDs. Each ED works on its own patients, but a patient can move between them.

## Decision

The emergency schema is shared by all hospitals. Every visit, box and board row carries its hospital, and the board is always filtered to the user's hospital. Who may see another hospital's patients is decided in access-control.

## Alternatives

- **A schema or database per hospital.** Not chosen: it would complicate cross-hospital rules such as one-active-ed-visit.

## Consequences

- Cross-hospital rules are plain queries.
- Every ED query must filter by hospital; a missing filter leaks another hospital's board.
- Verification: a test per board query that only the user's hospital is returned.
