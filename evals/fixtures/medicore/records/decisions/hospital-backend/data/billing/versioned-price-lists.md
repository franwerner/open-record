title: Price lists as versioned reference data
description: Price lists are versioned with validity dates; each charge stores the version it was priced with.
serves: specs/rule/billing/tariff-selection.md specs/flow/billing/load-price-lists.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

Prices change yearly or by agreement; old charges must keep their price.

## Decision

Each price list version has a validity start date; each charge stores the version used.

## Alternatives

None recorded.

## Consequences

- Verification: a test that a new version does not reprice older charges.
