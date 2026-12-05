---
title: Receive stock
description: Warehouse staff record the units received in a delivery, which become sellable.
status: accepted
components: [inventory]
initiated-by: [warehouse-staff]
body-hash: 0271dc279a45e35e12d1fd45de6e46db36cb27cd603f91b14881e1ce3c72cf95
---

## Purpose

@actor:warehouse-staff record the units of a supplier delivery as they are unpacked, so they become
sellable on the storefront within a minute (specs/quality/stock-freshness.md).

## Main flow

1. @actor:warehouse-staff start a receipt on the scanner and enter the supplier's delivery note number.
2. @actor:warehouse-staff scan each item's barcode; the scanner shows the variant, its SKU and the units
   counted so far.
3. @actor:warehouse-staff mark units that arrived damaged; they are counted but not received as stock.
4. @actor:warehouse-staff confirm the receipt.
5. The scanner sends it to `POST /v1/stock/receipts` with an idempotency key.
6. The inventory module records one `receipt` movement per variant and increases `on_hand` in that
   warehouse and in the variant's summary, in one transaction.
7. The inventory module publishes `stock.availability_changed` for each variant, and the storefront read model shows
   the new availability.
8. The scanner shows the receipt as accepted, with the units per variant.

## Branches

- **[2] A barcode is unknown** → the scanner refuses the scan with "Unknown barcode", and the item is
  set aside for @actor:merchant to create or map the variant.
- **[5] The scanner is offline** → the receipt is queued on the device for up to 10 minutes and sent
  when the connection returns.

## Edge cases

- A variant that was out of stock becomes buyable as soon as the receipt is applied, and any
  back-in-stock emails for it are sent.

## Scenarios

### Scenario: Delivery received

- **GIVEN** a variant with 0 units on hand in Leipzig
- **WHEN** @actor:warehouse-staff receive 24 units of it with delivery note `DN-88123`
- **THEN** a `receipt` movement of +24 with that reference exists and the variant shows "In stock"

### Scenario: Damaged units are not stocked

- **GIVEN** a delivery of 10 units, 2 of them damaged
- **WHEN** @actor:warehouse-staff mark the 2 as damaged and confirm the receipt
- **THEN** `on_hand` increases by 8 and the receipt records 2 damaged units

### Scenario: Repeated submission

- **GIVEN** a receipt already applied with idempotency key `k-5521`
- **WHEN** the scanner sends it again with `k-5521`
- **THEN** `on_hand` is unchanged and the scanner shows the original receipt
