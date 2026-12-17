title: Receive consignment implants
description: A warehouse clerk registers a supplier's consignment delivery from its delivery note, scanning each implant's UDI.
components: hospital-backend staff-web
initiated-by: warehouse-clerk
---
## Purpose

Supplier reps do not use MediCore; consignment stock enters through the @actor:warehouse-clerk.

## Main flow

1. The @actor:warehouse-clerk records the supplier and delivery-note reference.
2. They scan each implant's UDI (GS1 or HIBCC): device, lot, serial, expiry.
3. Each item is in consignment at the chosen location (central or OR).

## Errors facing the actor

- UDI already in consignment: "This UDI is already registered". It is not added.

## Scenarios

### Scenario: received

- **GIVEN** a delivery note with 6 knee prostheses
- **WHEN** the @actor:warehouse-clerk scans them into the OR
- **THEN** 6 items are in consignment in the OR

### Scenario: duplicate

- **GIVEN** a UDI already in consignment
- **WHEN** it is scanned again
- **THEN** the message "This UDI is already registered" is shown
