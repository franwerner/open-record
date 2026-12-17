title: Take next patient with SELECT FOR UPDATE SKIP LOCKED
description: Taking the next patient locks the first unlocked queue row with SELECT ... FOR UPDATE SKIP LOCKED, so two physicians never get the same patient.
serves: specs/flow/emergency/start-ed-assessment.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

Several physicians press "take next patient" at the same moments on a busy shift.

## Decision

The next patient is selected in queue order with `SELECT ... FOR UPDATE SKIP LOCKED`; a row locked by another physician's take is skipped.

## Alternatives

None recorded.

## Consequences

- No retries or conflicts are shown to physicians.
- Verification: a test with concurrent takes asserting distinct patients.
