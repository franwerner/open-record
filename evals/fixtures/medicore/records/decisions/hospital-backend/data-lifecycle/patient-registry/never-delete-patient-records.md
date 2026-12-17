title: Patient records are never deleted
description: Patient records are never physically or logically deleted; merged and deceased records stay.
serves: specs/rule/patient-registry/clinical-record-retention.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

Chilean law requires the clinical record to be kept for at least 15 years, and merged and deceased records are needed for unmerge, redirects and audit.

## Decision

Patient records are never deleted, physically or logically. Merged and deceased records stay; their state says what they are.

## Alternatives

- **Deleting after the legal retention period.** Not adopted.

## Consequences

- Storage grows without bound; archival may be needed later and would be its own decision.
- Verification: a test that no deletion path exists for patient records.
