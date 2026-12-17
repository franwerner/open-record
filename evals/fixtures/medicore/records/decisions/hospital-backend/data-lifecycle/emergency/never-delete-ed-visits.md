title: ED visits are never deleted
description: ED visits are part of the clinical record: kept at least 15 years and never deleted, cancelled pre-arrivals included.
serves: specs/rule/patient-registry/clinical-record-retention.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

ED visits are part of the clinical record, which Chilean law requires to be kept for at least 15 years.

## Decision

ED visits, including cancelled pre-arrivals and visits closed automatically, are never deleted, physically or logically.

## Alternatives

None recorded.

## Consequences

- Verification: a test that no deletion path exists for ED visits.
