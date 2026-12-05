---
title: Stock reservation
description: The states of a stock reservation from held to committed, released or expired.
status: accepted
components: [inventory]
body-hash: 527752c9025cde5769cc802ad6bded7e7c9a8fc9bdadbf39c5691d7b41eee817
---

## Purpose

The states of one stock reservation, from the start of a checkout until its units are either sold to an
order or returned to available stock (decisions/inventory/domain-logic/reservations-expire.md).

## States and transitions

- held → committed (the checkout places its order within 15 minutes; allocation ties the units to warehouses)
- held → released (the checkout removes the line or reduces its quantity before placing)
- held → expired (15 minutes pass without an order; the release job returns the units)
- committed → released (the order is cancelled before picking, or an edit removes the line)
- committed → fulfilled (the parcel holding the units is packed and the units leave the shelf)

## Scenarios

### Scenario: Checkout completes in time

- **GIVEN** a reservation in `held` created 6 minutes ago
- **WHEN** @actor:customer places the order
- **THEN** the reservation is `committed` and no longer expires

### Scenario: Checkout abandoned

- **GIVEN** a reservation in `held`
- **WHEN** 15 minutes pass without an order and the release job runs
- **THEN** the reservation is `expired` and its units are available again

### Scenario: Cancelled order releases committed stock

- **GIVEN** a reservation in `committed` for an order in `confirmed`
- **WHEN** the order is cancelled
- **THEN** the reservation is `released` and its units are available again

### Scenario: Expired reservation cannot be committed

- **GIVEN** a reservation in `expired`
- **WHEN** the checkout tries to place its order
- **THEN** checkout reserves again from available stock, or refuses with `out_of_stock` if none is left
