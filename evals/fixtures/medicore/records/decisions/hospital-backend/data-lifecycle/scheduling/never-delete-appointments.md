title: Appointments and referrals are never deleted
description: Appointments and referrals are part of the clinical record: kept at least 15 years and never deleted, cancelled ones included.
serves: specs/rule/patient-registry/clinical-record-retention.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

Appointments and referrals are part of the clinical record, which Chilean law requires to be kept for at least 15 years.

## Decision

Appointments and referrals are never deleted, physically or logically, including cancelled appointments and expired referrals. Their state says what they are.

## Alternatives

None recorded.

## Consequences

- Storage grows without bound, as for patient records.
- Verification: a test that no deletion path exists for appointments and referrals.
