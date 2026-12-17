title: First expire, first out
description: Picking suggests the lot that expires first; picking a later lot is allowed with a reason.
components: hospital-backend
---
## Purpose

Less stock expires on the shelf.

## Rule

- Every picking list suggests the lot with the nearest expiry at the source location.
- A @actor:warehouse-clerk can pick a later-expiring lot with a reason.

## Scenarios

### Scenario: suggested

- **GIVEN** lots expiring in March and June
- **WHEN** a picking list is made
- **THEN** the March lot is suggested

### Scenario: other lot

- **GIVEN** the March lot suggested
- **WHEN** the @actor:warehouse-clerk picks June without a reason
- **THEN** a reason is asked
