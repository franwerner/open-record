title: Surgical records are never deleted
description: Surgical cases, anesthesia records, checklists, counts and the implant register are kept at least 15 years and never deleted.
serves: specs/rule/patient-registry/clinical-record-retention.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

Surgical records are part of the clinical record, and implants may need tracing for decades.

## Decision

Surgical cases (including cancelled ones), anesthesia records, checklists, counts and the implant register are never deleted, physically or logically.

## Alternatives

None recorded.

## Consequences

- Verification: a test that no deletion path exists for these records.
