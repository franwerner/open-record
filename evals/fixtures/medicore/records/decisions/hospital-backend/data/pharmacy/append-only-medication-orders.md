title: Medication orders stored as append-only versions
description: Every change to a medication order is a new append-only version, as for notes and results.
serves: specs/lifecycle/pharmacy/medication-order.md specs/flow/pharmacy/modify-or-discontinue-prescription.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

What was ordered, when, and what the pharmacist verified must be reconstructable for every dose given.

## Decision

Medication orders are stored as append-only versions; each change, hold, verification or discontinuation adds a row. Earlier versions are never changed.

## Alternatives

None recorded beyond following the notes and results decisions.

## Consequences

- Each administered dose can be tied to the exact order version in force.
- Verification: a test that the pharmacy role cannot UPDATE or DELETE order versions.
