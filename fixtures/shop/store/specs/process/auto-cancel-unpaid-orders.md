---
title: Auto-cancel unpaid orders
description: Orders left unpaid past the payment window are cancelled and their stock released.
status: accepted
components: [orders, inventory]
initiated-by: [scheduler]
body-hash: 73239a88402ebd811ed9db3c10a8ddb9f7df6e2f784fa8aee397182b946a8e48
---

## Purpose

Orders whose payment was never authorised do not hold stock forever: once the payment window of 30
minutes after placing has passed, they are cancelled and their stock is released.

## Trigger

@actor:scheduler starts the job every 5 minutes.

## Main flow

1. The job selects orders in `pending-payment` placed more than 30 minutes ago, at most 500 per run,
   oldest first.
2. For each order, the job asks payments for the payment's state, in case an authorisation arrived but
   its event is not yet applied.
3. The job cancels the order with reason `payment_not_completed`, through the orders status transition.
4. The inventory module releases the order's committed stock.
5. Payments marks any open payment attempt for the order as abandoned.
6. @actor:customer (or @actor:guest, by the order's email) receives an email saying the order was
   cancelled because payment was not completed, with a link back to the cart.

## Edge cases

- An order whose authorisation is found at step 2 is not cancelled; the job applies the pending
  `payment.authorised` event instead and the order becomes `confirmed`.
- Orders in `on-hold` for fraud review are not touched: they are authorised and wait for
  @actor:support-agent.
- If more than 500 orders are due, the rest are cancelled by the next runs; an alert fires when more
  than 2,000 are due, which points to a payments outage.
- A failure on one order is logged and the job continues with the next.

## Scenarios

### Scenario: Unpaid order is cancelled after the window

- **GIVEN** an order in `pending-payment` placed 31 minutes ago, with 3 units committed
- **WHEN** the job runs
- **THEN** the order is `cancelled` with reason `payment_not_completed` and the 3 units are available

### Scenario: Late authorisation wins

- **GIVEN** an order placed 35 minutes ago whose authorisation succeeded but whose event is delayed
- **WHEN** the job runs
- **THEN** the order becomes `confirmed` and is not cancelled

### Scenario: Order inside the window is left alone

- **GIVEN** an order in `pending-payment` placed 20 minutes ago
- **WHEN** the job runs
- **THEN** the order stays in `pending-payment`
