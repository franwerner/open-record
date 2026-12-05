---
title: Shipment status
description: The states of a shipment from label created to delivered or lost.
status: accepted
components: [orders]
body-hash: 60667036196f70877274942f0f3a0c20a5a01e5f1c8f15cae04a21e56829d9e1
---

## Purpose

The states of one shipment, a parcel from one warehouse, from its label to its delivery or loss. An
order with several shipments has one of these per parcel
(decisions/orders/domain-logic/split-shipments.md).

## States and transitions

- label-created → in-transit (@actor:carrier scans the parcel at pickup)
- in-transit → out-for-delivery (@actor:carrier loads the parcel for the last mile)
- in-transit → exception (@actor:carrier reports a problem: damaged parcel, address issue, customs hold)
- in-transit → lost (no tracking event for 10 days, or @actor:carrier declares the parcel lost)
- out-for-delivery → delivered (@actor:carrier reports the parcel delivered)
- out-for-delivery → exception (the delivery attempt fails)
- exception → in-transit (@actor:carrier resumes the parcel's journey or schedules a new attempt)
- exception → lost (@actor:carrier declares the parcel lost, or no event for 10 days)

## Scenarios

### Scenario: Parcel delivered

- **GIVEN** a shipment in `label-created`
- **WHEN** @actor:carrier reports pickup, out for delivery and delivered
- **THEN** the shipment ends `delivered` and its delivery date starts the 30-day return window of its
  lines

### Scenario: Failed attempt then delivery

- **GIVEN** a shipment in `out-for-delivery`
- **WHEN** @actor:carrier reports a failed attempt, then a new attempt the next day that succeeds
- **THEN** the shipment goes through `exception` and `in-transit` and ends `delivered`

### Scenario: Silent parcel is declared lost

- **GIVEN** a shipment in `in-transit` with no event for 10 days, even after the daily poll
- **WHEN** the daily poll runs
- **THEN** the shipment becomes `lost` and is flagged for @actor:support-agent to reship or refund

### Scenario: Delivered is final

- **GIVEN** a shipment in `delivered`
- **WHEN** @actor:carrier sends an older `in-transit` event late
- **THEN** the event is stored in the history and the shipment stays `delivered`
