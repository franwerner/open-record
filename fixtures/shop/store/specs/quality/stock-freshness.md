---
title: Stock freshness
description: How soon received or sold stock is reflected in what the storefront shows as available.
status: accepted
components: [inventory]
qualifies: [specs/flow/receive-stock.md]
body-hash: aaf45192bdc9433ed55488b99bfe682470018d1072f23de89063e0674b295aa0
---

## Purpose

How soon a change in stock (units received, reserved, sold, released) is reflected in the availability
@actor:customer sees on the storefront and through the API (specs/flow/receive-stock.md).

## Scenarios

### Scenario: Received stock shows on the storefront

- **GIVEN** a variant shown as out of stock
- **WHEN** @actor:warehouse-staff confirm a receipt of units for it
- **THEN** the product page and the API show it as in stock
- **MEASURE** within 60 seconds for 99% of receipts, measured from the receipt's commit to the read model update, over a rolling 7 days
- **VERIFIED-IN** production — dashboard "Inventory / read model lag", panel "receipt to storefront p99"
- **VERIFIED-IN** pre-release — nightly staging test that posts a receipt and polls the product API

### Scenario: Sold-out variant stops being offered

- **GIVEN** a variant whose last available unit was just reserved by a checkout
- **WHEN** another @actor:customer opens its product page
- **THEN** the page shows it as out of stock
- **MEASURE** within 10 seconds for 95% of reservations at a peak load of 300 reservations per minute
- **VERIFIED-IN** pre-release — weekly load test "flash-sale" against staging
- **VERIFIED-IN** production — dashboard "Inventory / read model lag", panel "reservation to storefront p95"

### Scenario: Expired reservations come back

- **GIVEN** a reservation that expired 15 minutes after its checkout started
- **WHEN** the release job runs
- **THEN** the units are shown as available again
- **MEASURE** within 2 minutes of `expires_at` for 99% of reservations, over a rolling 24 hours
- **VERIFIED-IN** production — alert "reservation release overdue", fired when the oldest overdue reservation passes 5 minutes

### Scenario: Checkout never trusts a stale figure

- **GIVEN** a storefront showing a variant as available while it has just sold out
- **WHEN** @actor:customer starts checkout with it
- **THEN** checkout reads stock from the inventory module, not the read model, and answers `out_of_stock`
- **MEASURE** 0 orders placed for unavailable units per month
- **VERIFIED-IN** production — monthly reconciliation of committed units against on hand per warehouse
