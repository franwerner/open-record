title: Pharmacy records are never deleted
description: Medication orders, dispensing records, stock movements and the libro de control are kept at least 15 years and never deleted, beyond the shorter legal minimum.
serves: specs/rule/patient-registry/clinical-record-retention.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

Medication records are part of the clinical record. The legal minimum for the libro de control is shorter than 15 years; MediCore's policy is longer.

## Decision

Medication orders, dispensing records, stock movements and the libro de control are never deleted, physically or logically.

## Alternatives

- **Keeping the libro de control only for its legal minimum.** Rejected: MediCore's 15-year retention wins.

## Consequences

- Verification: a test that no deletion path exists for these records.
