---
title: Pick and pack an order
description: "Warehouse staff pick an order's items, pack them and hand the parcel to a carrier."
status: accepted
components: [inventory, orders]
initiated-by: [warehouse-staff]
body-hash: 6987530650501125f0d86ae26bd0357f3a034a5ff9d9b63393af7e0ef5f4b169
---

## Purpose

@actor:warehouse-staff pick the items allocated to their warehouse for an order, pack them into one
parcel per shipment, and hand it to @actor:carrier, which ships it.

## Main flow

1. @actor:warehouse-staff open the pick list on the scanner: shipments of confirmed orders allocated to
   their warehouse, oldest order first.
2. @actor:warehouse-staff scan the first item of a shipment; inventory publishes
   `inventory.picking_started` and the order becomes `picking`, even if another warehouse holds the
   rest of the order.
3. @actor:warehouse-staff scan every item of the shipment from its shelf location.
4. @actor:warehouse-staff pack the items and weigh the parcel at the packing station.
5. The orders module buys the label from @actor:carrier for the parcel's weight and the shipping
   option the order paid for; the shipment becomes `label-created`.
6. @actor:warehouse-staff print the label and packing slip, close the parcel and confirm packing.
7. The inventory module records a `shipment` movement per variant, decreasing `on_hand` and
   `committed` in that warehouse.
8. @actor:carrier collects the parcel and scans it at pickup, which moves the shipment to `in-transit`
   (specs/process/handle-shipment-update.md).

## Branches

- **[3] An item is not on its shelf** → @actor:warehouse-staff report it short; the shipment is
  paused, an `adjustment` count is requested for that location, and @actor:support-agent decides
  whether to wait, split or remove the line.
- **[3] A wrong item is scanned** → the scanner refuses it with "Not in this order".

## Scenarios

### Scenario: Shipment packed and handed over

- **GIVEN** a confirmed order with 2 items allocated to Rotterdam
- **WHEN** @actor:warehouse-staff pick, pack and label it, and @actor:carrier scans the parcel
- **THEN** `on_hand` and `committed` drop by 2 in Rotterdam and the order is `shipped`

### Scenario: First scan stops cancellation

- **GIVEN** a confirmed order not yet picked
- **WHEN** @actor:warehouse-staff scan its first item
- **THEN** the order is `picking` and @actor:customer can no longer cancel it

### Scenario: Missing item pauses the shipment

- **GIVEN** a shipment whose second item is not on its shelf
- **WHEN** @actor:warehouse-staff report it short
- **THEN** the shipment is paused and no label is bought
