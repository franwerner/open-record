title: Receive supplies
description: A warehouse clerk records a delivery at the central warehouse against its ERP purchase order: item, lot, expiry, quantity and UDI where applicable.
components: hospital-backend staff-web
initiated-by: warehouse-clerk
---
## Purpose

Every lot entering a hospital is recorded so it can be traced and recalled. Purchase orders live in the ERP. Done by the @actor:warehouse-clerk.

## Main flow

1. The @actor:warehouse-clerk enters the ERP purchase-order reference and scans each item: GTIN, lot, expiry, quantity, and UDI for traceable devices.
2. The lots are in stock at the hospital's central warehouse.

## Errors facing the actor

- Unknown GTIN: "Item not in the item master". It is not received.
- Expired lot: "This lot is expired". It is not received.

## Scenarios

### Scenario: received

- **GIVEN** a delivery of 200 IV cannulas for PO 4512
- **WHEN** the @actor:warehouse-clerk scans them
- **THEN** 200 are in stock at the central warehouse with lot and expiry

### Scenario: unknown item

- **GIVEN** a product whose GTIN the item master lacks
- **WHEN** it is scanned
- **THEN** the message "Item not in the item master" is shown
