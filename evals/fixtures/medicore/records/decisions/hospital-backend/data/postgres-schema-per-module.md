title: PostgreSQL 16, one schema per module
description: One PostgreSQL 16 database with one schema per module; no module reads another module's schema, enforced by database roles.
depends-on: decisions/hospital-backend/structure/modular-monolith.md
---
## Context

The modular monolith keeps modules separate inside one deployable. Without a storage rule, modules would join across each other's tables and the boundaries would erode.

## Decision

- One PostgreSQL 16 database.
- One schema per module.
- No module reads or writes another module's schema. This is enforced by database roles: each module connects with a role that only has rights on its own schema.

## Alternatives

- **No other relational store was recorded as considered.**
- **A separate search engine (OpenSearch) for patient search.** Rejected for now; see the patient-registry name-search decision.

## Consequences

- Cross-module data needs go through events or a module's published interface, never SQL.
- A module can later move to its own database without untangling joins.
- Verification: the dependency and infrastructure diff shows PostgreSQL as the only database. Role grants are checked against the one-schema-per-module rule.
