title: Receive a drug delivery
description: A pharmacy technician records a delivery: drug, lot, expiry and quantity; purchase orders stay in the ERP.
components: hospital-backend staff-web
initiated-by: pharmacy-technician
---
## Purpose

Every lot entering a pharmacy is recorded, so it can be traced to every patient and recalled. Purchase orders live in the network's ERP, outside MediCore. Done by the @actor:pharmacy-technician.

## Main flow

1. The @actor:pharmacy-technician scans or enters each product: drug, lot, expiry date and quantity, and the supplier's delivery reference.
2. The lots are in stock at that pharmacy site.

## Branches

- **[1] a controlled drug**: the receipt is also recorded in the libro de control.

## Errors facing the actor

- Expiry date in the past: "This lot is expired". It is not received.
- Drug not in the formulary: "Not a formulary drug". It is received only against an approved non-formulary request.

## Scenarios

### Scenario: delivery received

- **GIVEN** a delivery of 100 ceftriaxone vials, lot L123, expiring next year
- **WHEN** the @actor:pharmacy-technician records it
- **THEN** lot L123 is in stock with 100 vials

### Scenario: expired lot

- **GIVEN** a lot expired last month
- **WHEN** it is recorded
- **THEN** the message "This lot is expired" is shown and it is not received
