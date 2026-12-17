title: Drug stock as an append-only movement ledger with balances
description: Every stock movement is appended to a ledger; a balance per location and lot is updated in the same transaction; a check constraint forbids negative stock.
serves: specs/flow/pharmacy/receive-drug-stock.md specs/flow/pharmacy/transfer-stock.md specs/flow/pharmacy/withdraw-ward-stock.md specs/flow/pharmacy/adjust-stock.md
depends-on: decisions/hospital-backend/data/postgres-schema-per-module.md decisions/hospital-backend/structure/shared-ledger-library.md
---
## Context

Stock is tracked per pharmacy site and ward location and per lot, with controlled drugs needing a full history.

## Decision

- Every movement (receipt, transfer, dispense, withdrawal, return, waste, adjustment) is appended to a movement ledger and never changed.
- A balance per location and lot is updated in the same transaction.
- A database check constraint forbids a negative balance.

## Alternatives

- **A balance table only.** Not chosen.
- **Full event sourcing.** Not chosen.

The reasons beyond the proposal itself were not recorded.

## Consequences

- Balances can always be rebuilt from the ledger.
- The ledger behaviour comes from the core shared ledger library; pharmacy keeps its own tables.
- Verification: a test that a movement that would make stock negative fails.
