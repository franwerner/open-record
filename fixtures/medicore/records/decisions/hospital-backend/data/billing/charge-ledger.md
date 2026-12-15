title: Charges as an append-only ledger
description: Charges are an append-only ledger; corrections are reversal entries; account balances are updated in the same transaction.
serves: specs/rule/billing/charge-traceability.md specs/flow/billing/correct-charge.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

Every charge must be explainable and every correction visible.

## Decision

Charges are appended to a ledger and never changed; a correction is a reversal entry (and a new charge if needed). Account balances are updated in the same transaction.

## Alternatives

None recorded beyond following the pharmacy stock ledger.

## Consequences

- Verification: a test that the billing role cannot UPDATE or DELETE charges.
