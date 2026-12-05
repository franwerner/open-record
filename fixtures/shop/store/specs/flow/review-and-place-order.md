---
title: Review and place the order
description: A customer reviews totals, taxes and shipping, and places the order.
status: accepted
components: [checkout, payments, inventory]
initiated-by: [customer]
body-hash: 1c7652c65972200e11601132bd88f5d1024519e91f8e01ec742bb14b2e08599d
---

## Purpose

@actor:customer sees the final totals, taxes and shipping in one place and places the order, which
creates it, commits its stock and authorises the payment.

## Main flow

1. The system shows the lines, subtotal, each discount, shipping, tax, store credit applied and total, all computed on the server.
2. The storefront generates an idempotency key for this submission.
3. @actor:customer presses "place order".
4. The system recomputes every total and compares it with the cart shown at step 1.
5. The system checks the stock reservation is still active and the shipping quote still valid.
6. The system creates the order in `pending-payment` with its lines, prices and addresses copied, and commits the reservation to it, in one transaction.
7. The system asks @actor:payment-provider to authorise the order's card amount.
8. The system shows the confirmation page with the order number.

## Branches

- **[4] A price, discount or line changed** → the order is refused with `cart_changed` and the review step is shown again with the new totals.
- **[5] The reservation expired and stock is still there** → it is reserved again and placement continues.
- **[5] The reservation expired and stock is gone** → `reservation_expired` names the short lines.
- **[7] The provider asks for a challenge** → the challenge opens before step 8 (`specs/flow/pay-by-card.md`).
- **[7] The authorisation is declined** → the order stays in `pending-payment` and `payment_declined` offers to pay with another card.

## Edge cases

- A second press, or a network retry, with the same idempotency key returns the same order and never authorises twice.
- If the tax service did not answer, the order is placed with fallback rates and marked `tax_estimated`.

## Scenarios

### Scenario: Order placed and authorised

- **GIVEN** a checkout with an active reservation, a valid quote and a card
- **WHEN** @actor:customer places the order
- **THEN** the order exists, its stock is committed, its card amount is authorised and the confirmation page shows its number

### Scenario: Double submission

- **GIVEN** a place-order request that already created an order
- **WHEN** the same request arrives again with the same idempotency key
- **THEN** the same order number is returned and only one authorisation exists

### Scenario: Declined card leaves an unpaid order

- **GIVEN** a card the issuer declines
- **WHEN** @actor:customer places the order
- **THEN** the order exists in `pending-payment` with its stock held, and `payment_declined` is shown
