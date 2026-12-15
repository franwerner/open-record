title: MAR records are never deleted
description: Medication administration records are kept at least 15 years and never deleted.
serves: specs/rule/patient-registry/clinical-record-retention.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

Administration records are part of the clinical record.

## Decision

Dose events, double checks, overrides and infusion records are never deleted, physically or logically.

## Alternatives

None recorded.

## Consequences

- Verification: a test that no deletion path exists for MAR records.
