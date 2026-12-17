title: One shared stock ledger library in core
description: Pharmacy and supplies use one stock ledger library from core (append-only movements, balances in the same transaction, no negative stock), each keeping its own tables in its own schema.
serves: specs/rule/supplies/supply-ledger.md specs/flow/pharmacy/transfer-stock.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md
---
## Context

Pharmacy and supplies need the same ledger behaviour: append-only movements, per-location and per-lot balances, no negative stock, transfers in transit.

## Decision

- core provides one stock ledger library used by pharmacy and supplies.
- Each module keeps its own ledger and balance tables in its own schema; the library never crosses schemas.

## Alternatives

- **Two separate implementations of the same design.** Rejected.

## Consequences

- A fix to ledger behaviour applies to both modules at once.
- Verification: the library's own tests, plus each module's negative-stock test.
