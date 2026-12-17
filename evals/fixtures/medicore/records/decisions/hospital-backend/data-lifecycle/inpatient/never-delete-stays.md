title: Inpatient stays and nursing records are never deleted
description: Stays, bed history and nursing records are part of the clinical record: kept at least 15 years and never deleted.
serves: specs/rule/patient-registry/clinical-record-retention.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

Inpatient stays and nursing records are part of the clinical record, which Chilean law requires to be kept for at least 15 years.

## Decision

Stays, their bed history, handovers, assessments and care plans are never deleted, physically or logically.

## Alternatives

None recorded.

## Consequences

- Verification: a test that no deletion path exists for these records.
