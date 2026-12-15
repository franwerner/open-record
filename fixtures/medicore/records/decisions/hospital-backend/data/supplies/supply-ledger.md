title: Supply stock in the shared ledger, in the supplies schema
description: Supply stock uses the core shared ledger library with its own tables in the supplies schema; consignment items are tracked by UDI outside hospital-owned balances.
serves: specs/rule/supplies/supply-ledger.md specs/rule/supplies/consignment-ownership.md
depends-on: decisions/hospital-backend/structure/shared-ledger-library.md
---
## Context

Supplies has the same ledger needs as pharmacy, plus consignment stock owned by suppliers.

## Decision

- Supply stock uses the core shared ledger library, with its tables in the supplies schema.
- Consignment items are tracked per UDI in their own records, never in hospital-owned balances, until implanted.

## Alternatives

None recorded beyond the core decision.

## Consequences

- Verification: tests that consignment items never appear in stock value or reorder suggestions.
