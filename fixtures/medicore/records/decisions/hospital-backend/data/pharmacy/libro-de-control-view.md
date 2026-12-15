title: The libro de control is a read-only view of the ledger
description: The libro de control is a view over controlled-drug movements in the stock ledger, never editable; corrections appear only as new entries.
serves: specs/rule/pharmacy/controlled-substance-rules.md specs/flow/pharmacy/print-libro-de-control.md
depends-on: decisions/hospital-backend/data/pharmacy/stock-ledger.md
---
## Context

The libro de control must be complete and tamper-evident for ISP/SEREMI inspection.

## Decision

The libro de control is a database view over controlled-drug movements in the stock ledger, with running balances. It cannot be edited; corrections, such as a discrepancy closure, appear only as new ledger entries.

## Alternatives

None recorded.

## Consequences

- The book and stock can never disagree.
- Verification: a test that no write path exists to the book other than ledger movements.
