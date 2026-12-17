title: Append-only demographics history in the same transaction
description: Every demographic change is written to an append-only history table in the same transaction as the change.
serves: specs/flow/patient-registry/update-patient-demographics.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

update-patient-demographics requires every change kept with old value, new value, who and when, including changes coming from the national registry.

## Decision

Each change to a patient's demographics writes a row to an append-only history table in the patient-registry schema, in the same transaction as the change itself. Rows are never updated or deleted.

## Alternatives

- **Database temporal tables.** Rejected: PostgreSQL has no native temporal tables.
- **Event sourcing the patient.** Rejected: the team has no experience with it.

## Consequences

- History cannot drift from the current state, since both commit or neither does.
- Verification: a migration linter, and a test that a change without its history row cannot commit.
