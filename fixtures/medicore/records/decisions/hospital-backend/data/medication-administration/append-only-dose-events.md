title: Administration records as append-only dose events
description: Every administration action (given, held, refused, double check, override, infusion event, correction) is an append-only event.
serves: specs/lifecycle/medication-administration/scheduled-dose.md specs/flow/medication-administration/correct-administration-record.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

What was given, when and by whom must never be rewritten.

## Decision

Administration actions are stored as append-only events; a correction is a new entered-in-error event, never a change.

## Alternatives

None recorded beyond following the notes, results and orders decisions.

## Consequences

- Verification: a test that the MAR role cannot UPDATE or DELETE dose events.
