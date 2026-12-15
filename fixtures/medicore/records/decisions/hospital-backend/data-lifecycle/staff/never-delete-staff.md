title: Staff records are never deleted
description: Profiles, credentials, rotas, on-call rotas and absences are kept at least 15 years and never deleted, because they answer who was on duty during a clinical event or an incident.
serves: specs/rule/patient-registry/clinical-record-retention.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

Investigating a clinical event or an incident means knowing who was on duty and credentialed at the time.

## Decision

Staff profiles, credentials, rotas, on-call rotas and absences are kept at least 15 years and never deleted.

## Alternatives

- **The labour-law minimum.** Rejected: rotas are part of the record of care.

## Consequences

- Verification: a test that no deletion path exists for these records.
