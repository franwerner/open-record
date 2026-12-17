title: Billing records are never deleted
description: Accounts, charges, claims and payments are kept at least 15 years and never deleted; card data is never stored at all.
serves: specs/rule/patient-registry/clinical-record-retention.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

Billing records explain what was charged for clinical care, which is kept 15 years.

## Decision

Accounts, charges, claims and payments are kept like the clinical record: at least 15 years, never deleted. Card data is never stored.

## Alternatives

- **The tax-law minimum.** Not chosen: billing follows the clinical record.

## Consequences

- Verification: a test that no deletion path exists for billing records.
