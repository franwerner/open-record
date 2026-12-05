---
title: Order status
description: The states of an order from pending payment to closed, cancelled or returned.
status: accepted
components: [orders]
body-hash: 8d3df0bec815fb284519aae3326dc2f27e642ed2798feb22697d979f421f5b4b
---

## Purpose

The states an order goes through from the moment it is placed until nothing more can happen to it. Only
the orders module changes them (decisions/orders/domain-logic/orders-own-order-status.md).

## States and transitions

- pending-payment → confirmed (@actor:payment-provider authorises the card and the fraud score lets it proceed)
- pending-payment → on-hold (the fraud score asks for a manual review)
- pending-payment → cancelled (@actor:customer cancels, or the 30-minute payment window passes unpaid)
- on-hold → confirmed (@actor:support-agent clears the review)
- on-hold → cancelled (@actor:support-agent refuses the order, or @actor:customer cancels)
- confirmed → picking (@actor:warehouse-staff scan the first item of the order)
- confirmed → cancelled (@actor:customer or @actor:support-agent cancels before picking)
- picking → partially-shipped (one of several shipments is handed to @actor:carrier)
- picking → shipped (every shipment is handed to @actor:carrier)
- partially-shipped → shipped (the last remaining shipment is handed to @actor:carrier)
- shipped → delivered (@actor:carrier reports every shipment delivered)
- delivered → closed (30 days have passed since the last delivery and no return is open)
- delivered → returned (every line has been returned and refunded)

## Scenarios

### Scenario: Normal order from payment to closing

- **GIVEN** an order in `pending-payment`
- **WHEN** the card is authorised, the order is picked, shipped in one parcel, delivered, and 30 days pass
- **THEN** it goes through `confirmed`, `picking`, `shipped`, `delivered` and ends `closed`

### Scenario: No cancellation once picking started

- **GIVEN** an order in `picking`
- **WHEN** a cancellation is requested
- **THEN** it is refused and the order stays in `picking`

### Scenario: Unpaid order is cancelled

- **GIVEN** an order in `pending-payment` placed 30 minutes ago with no authorisation
- **WHEN** the auto-cancel job runs
- **THEN** the order is `cancelled` and never reaches `confirmed`

### Scenario: Partial return keeps the order delivered

- **GIVEN** an order in `delivered` with three lines
- **WHEN** one line is returned and refunded
- **THEN** the order stays `delivered` and later becomes `closed`, not `returned`
