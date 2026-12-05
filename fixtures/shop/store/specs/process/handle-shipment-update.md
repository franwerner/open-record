---
title: Handle a shipment update
description: A carrier reports a tracking event, which moves the shipment and its order forward.
status: accepted
components: [orders]
initiated-by: [carrier]
body-hash: 5e0d9d66dd36fba9483d554f07edbeffdfc0c3cd474eab562651e9ca536b9c38
---

## Purpose

A tracking event from @actor:carrier moves its shipment through specs/lifecycle/shipment-status.md and,
when it completes a step for the whole order, moves the order too.

## Trigger

@actor:carrier posts a tracking event to `/v1/webhooks/carriers/<code>`, or the daily poll
started by @actor:scheduler at 04:00 fetches events for shipments with no event for 48 hours
(see the tracking-by-webhook decision of orders).

## Main flow

1. The webhook endpoint verifies @actor:carrier's signature and answers `401` if it is invalid.
2. The endpoint stores the event, deduplicated on @actor:carrier's event id, and answers `200`.
3. A job maps @actor:carrier's status code to a shipment state using its mapping table.
4. The job applies the transition to the shipment if it is allowed, and stores the event time and
   location in the tracking history.
5. When the shipment reaches `in-transit` for the first time, orders publishes `shipment.dispatched`
   with the shipment's amount, and payments captures it.
6. When the shipment reaches `delivered`, orders publishes `order.shipment_delivered` and records the
   delivery date that starts the shipment's 30-day return window.
7. The job recomputes the order's status from all its shipments: `partially-shipped`, `shipped` or
   `delivered`, and changes it if it differs.

## Edge cases

- An event older than the shipment's latest one is stored in the history but moves nothing.
- An unknown @actor:carrier status code is stored and logged as a warning; the shipment does not move.
- A `delivered` event after `lost` moves the shipment to `delivered` and is flagged for
  @actor:support-agent, since a replacement may already have been sent.

## Scenarios

### Scenario: First scan ships the order

- **GIVEN** an order with one shipment in `label-created`
- **WHEN** @actor:carrier posts a pickup scan event
- **THEN** the shipment is `in-transit`, the order is `shipped` and payments captures the order amount

### Scenario: Duplicate webhook is ignored

- **GIVEN** an event id already applied to a shipment
- **WHEN** @actor:carrier posts the same event again
- **THEN** the answer is `200` and the shipment and order are unchanged

### Scenario: Last of two parcels delivered

- **GIVEN** an order with two shipments, one `delivered` and one `out-for-delivery`
- **WHEN** @actor:carrier reports the second one delivered
- **THEN** the order becomes `delivered`
