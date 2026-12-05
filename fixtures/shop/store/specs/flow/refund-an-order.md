---
title: Refund an order
description: A support agent refunds all or part of a captured payment.
status: accepted
components: [payments, orders]
initiated-by: [support-agent]
body-hash: 5bc28a864fb6719b2cbbbacc5ae6c56a5ccf9c0121d6d792cdb6b4a65e358371
---

## Purpose

@actor:support-agent returns all or part of what was captured for an order to the card that paid,
within the limits of `specs/rule/refund-limits.md`.

## Main flow

1. @actor:support-agent opens the order in the back office and chooses "refund".
2. The system shows each capture with its amount, what was already refunded and what is left.
3. @actor:support-agent selects lines and quantities, or types an amount, and picks a reason: `return`, `damaged`, `missing_item`, `price_adjustment` or `other`.
4. The system checks the amount against what is left on the captures and against the agent's limit.
5. The system creates one refund per capture used, most recent capture first, in `requested`.
6. The system sends each refund to @actor:payment-provider with an idempotency key, and moves it to `submitted`.
7. The system moves each refund to `succeeded` when the provider's webhook confirms it.
8. The system emails @actor:customer the amount refunded and that it may take 5 to 10 days to appear.

## Branches

- **[4] The amount exceeds what is left** → the refund is refused, showing the maximum.
- **[4] The amount exceeds the agent's limit** → the refund waits in `pending_approval` for @actor:merchant with the owner or manager role.
- **[2] The payment is authorised but not captured** → refund is not offered; the order is edited or cancelled instead, which lowers or voids the authorisation.
- **[7] The provider reports the refund failed** → it moves to `failed` and @actor:support-agent sees the reason on the order.

## Scenarios

### Scenario: Partial refund of one line

- **GIVEN** an order captured for 80.00 EUR with a 25.00 EUR line
- **WHEN** @actor:support-agent refunds that line with reason `damaged`
- **THEN** a 25.00 EUR refund is submitted against the capture, and 55.00 EUR remains refundable

### Scenario: Refund above what is left

- **GIVEN** a capture of 40.00 EUR with 30.00 EUR already refunded
- **WHEN** @actor:support-agent asks to refund 15.00 EUR
- **THEN** the refund is refused and 10.00 EUR is shown as the maximum

### Scenario: Split order refunded across captures

- **GIVEN** an order captured in two shipments of 30.00 and 50.00 EUR
- **WHEN** @actor:support-agent refunds 60.00 EUR
- **THEN** two refunds are created: 50.00 EUR against the second capture and 10.00 EUR against the first
