title: Orders, specimens, results and reports are never deleted
description: Orders, specimens, result versions and imaging reports are part of the clinical record: kept at least 15 years and never deleted.
serves: specs/rule/patient-registry/clinical-record-retention.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

Orders, results and reports are part of the clinical record, which Chilean law requires to be kept for at least 15 years.

## Decision

Orders (including cancelled ones), specimens (including rejected ones), every result version and imaging reports are never deleted, physically or logically.

## Alternatives

None recorded.

## Consequences

- Verification: a test that no deletion path exists for these records.
