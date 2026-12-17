title: Supply movement history is never deleted
description: All supply stock movements, consumption and consignment records are kept at least 15 years and never deleted.
serves: specs/rule/patient-registry/clinical-record-retention.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

Consumption is part of the clinical and billing record; recalls may reach back years.

## Decision

All supply stock movements, consumption and consignment records are kept at least 15 years and never deleted.

## Alternatives

None recorded.

## Consequences

- Verification: a test that no deletion path exists for supply movements.
