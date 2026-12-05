---
title: Capture authorised payments
description: Authorised payments are captured when their order ships, and voided when it is cancelled.
status: accepted
components: [payments, orders]
initiated-by: [event-bus]
body-hash: 6efcc628529fb86c5f0169d8ce89d08f5e89a30efa216aef301f5bc8c8526e31
---

## Purpose

Money is taken from the card only when goods leave: each shipment captures its share of the
authorisation, and a cancelled order releases it.

## Trigger

@actor:event-bus delivers `shipment.dispatched` when a parcel is handed to @actor:carrier, or
`order.cancelled` when an order is cancelled before it ships.

## Main flow

1. Payments receives the event and finds the order's authorised payment.
2. Payments computes the amount to capture: the shipment's lines with their discounts and tax, plus the order's shipping on its first shipment, or everything left on the last one.
3. Payments creates a capture row for that amount, with an idempotency key derived from it.
4. Payments asks @actor:payment-provider to capture the amount against the authorisation.
5. Payments appends a `captured` or `partially_captured` payment event with the provider's reference.
6. Payments publishes `payment.captured` through the outbox.

## Edge cases

- On `order.cancelled`, steps 2 to 5 become a void of the whole authorisation and a `voided` event; nothing is captured.
- A second delivery of the same event finds the capture row already there and does nothing.
- An authorisation older than 6 days is renewed before capturing (`decisions/payments/domain-logic/authorise-then-capture.md`).
- A temporary failure at step 4 hands the capture to `specs/process/retry-failed-captures.md`; a permanent one flags the order.

## Scenarios

### Scenario: Single shipment captured in full

- **GIVEN** an order authorised for 72.40 EUR shipping in one parcel
- **WHEN** `shipment.dispatched` arrives for that parcel
- **THEN** 72.40 EUR is captured and the payment moves to `captured`

### Scenario: Split order captured per shipment

- **GIVEN** an order authorised for 100.00 EUR, with a first shipment worth 35.00 EUR plus 5.00 EUR of shipping
- **WHEN** the first shipment is dispatched
- **THEN** 40.00 EUR is captured, the payment is `partially_captured`, and 60.00 EUR stays authorised for the second shipment

### Scenario: Cancelled order voided

- **GIVEN** an authorised order that has not started picking
- **WHEN** `order.cancelled` arrives
- **THEN** the authorisation is voided and no capture exists for the order
