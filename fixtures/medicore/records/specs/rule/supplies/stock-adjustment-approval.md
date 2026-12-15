title: Stock adjustment approval
description: Count adjustments above CLP 200,000 or above 10% of an item's stock at a location need the warehouse supervisor's approval.
components: hospital-backend
---
## Purpose

Large stock differences can hide loss or theft; they need a second look.

## Rule

- A count adjustment whose value exceeds CLP 200,000, or whose quantity exceeds 10% of the item's stock at that location, takes effect only after the warehouse supervisor (a role) approves it.
- Smaller adjustments take effect with the counter's reason.

## Scenarios

### Scenario: small

- **GIVEN** a CLP 15,000 difference of 2% of the item
- **WHEN** the @actor:warehouse-clerk adjusts it with a reason
- **THEN** it takes effect

### Scenario: over value

- **GIVEN** a CLP 250,000 difference
- **WHEN** the @actor:warehouse-clerk adjusts it
- **THEN** it waits for the warehouse supervisor

### Scenario: over percentage

- **GIVEN** an item with 50 in stock counted at 44
- **WHEN** it is adjusted
- **THEN** it waits for the warehouse supervisor (12%)
