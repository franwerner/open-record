title: Return a supply
description: An unused item recorded as consumed is returned, reversing the consumption; unused sub-stock goes back to the central warehouse.
components: hospital-backend nurse-mobile staff-web
initiated-by: nurse warehouse-clerk
---
## Purpose

Mistakes and leftovers must not stay on a patient's account or a ward shelf. Done by the @actor:nurse or @actor:warehouse-clerk.

## Main flow

1. The @actor:nurse returns an item consumed by mistake: the consumption is reversed and the charge with it.
2. The @actor:warehouse-clerk returns unused sub-stock to the central warehouse.

## Scenarios

### Scenario: reversed

- **GIVEN** a kit consumed against the wrong patient
- **WHEN** the @actor:nurse returns it
- **THEN** the consumption and its charge are reversed

### Scenario: back to warehouse

- **GIVEN** surplus on ward 3B
- **WHEN** the @actor:warehouse-clerk returns it
- **THEN** central stock increases
