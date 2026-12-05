---
title: Close delivered orders
description: Orders delivered longer ago than the return window are closed.
status: accepted
components: [orders]
initiated-by: [scheduler]
body-hash: 9375e3e8668750ed65afeb3e22644f372e74941b78e229a86e59c8623f173586
---

## Purpose

An order closes once nothing more can happen to it: every shipment is delivered, the 30-day return
window of the last delivery has ended, and no return is open.

## Trigger

@actor:scheduler starts the job every day at 02:00 store time.

## Main flow

1. The job selects orders in `delivered` whose last shipment was delivered more than 30 days ago.
2. The job skips orders with a return in `requested`, `approved` or `received`.
3. The job moves each remaining order to `closed` through the orders status transition.
4. The orders module publishes `order.closed` through the outbox.
5. The order page shows the order as "Completed" and no longer offers "Return items".

## Edge cases

- An order skipped for an open return is picked up again on a later run once the return ends as
  `refunded`, `rejected`, `expired` or `cancelled`.
- An order with a return accepted after the window by @actor:support-agent stays open until that return
  ends.
- An order whose lines were all returned and refunded is `returned`, not `closed`, and the job never
  selects it.
- The window is counted in the store's time zone, so an order delivered on 1 March closes in the run of
  1 April at the earliest.

## Scenarios

### Scenario: Order closes after the window

- **GIVEN** an order in `delivered` whose only shipment was delivered 31 days ago, with no return
- **WHEN** the job runs
- **THEN** the order is `closed` and `order.closed` is published

### Scenario: Open return keeps the order open

- **GIVEN** an order delivered 40 days ago with a return in `approved`
- **WHEN** the job runs
- **THEN** the order stays `delivered`

### Scenario: Split order waits for its last delivery

- **GIVEN** an order with one shipment delivered 35 days ago and one delivered 10 days ago
- **WHEN** the job runs
- **THEN** the order stays `delivered` until 30 days after the second delivery
