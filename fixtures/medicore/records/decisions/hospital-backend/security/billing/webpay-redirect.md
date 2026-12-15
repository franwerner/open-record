title: Portal payments by Webpay Plus redirect; card data never stored
description: Portal payments use the Webpay Plus redirect flow; card data never touches MediCore; a payment is applied only after the server-side commit confirms it, idempotently per transaction token.
serves: specs/flow/billing/pay-in-portal.md
---
## Context

Patients pay balances in the portal by card.

## Decision

- Payments use the Webpay Plus redirect flow of the @actor:payment-gateway; card data is entered only on Transbank's pages and never touches or is stored by MediCore.
- A payment is applied only after MediCore's server-side commit call confirms it, idempotently per transaction token.

## Alternatives

None recorded.

## Consequences

- MediCore stays out of card-data compliance scope.
- Verification: a test that a forged return without a confirmed commit applies nothing, and that the same token twice applies once.
