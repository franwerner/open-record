title: Transfer supplies between hospitals
description: A warehouse clerk dispatches stock to another hospital; it is in transit until a warehouse clerk there receives it.
components: hospital-backend staff-web
initiated-by: warehouse-clerk
---
## Purpose

Hospitals lend each other stock. Done by the @actor:warehouse-clerk at each end.

## Main flow

1. At the origin, the @actor:warehouse-clerk dispatches items and lots to another hospital; the stock is in transit.
2. At the destination, a @actor:warehouse-clerk receives it, scanning each item; the stock lands there.

## Branches

- **[2] received short**: the difference is flagged to both warehouse supervisors.

## Scenarios

### Scenario: transfer

- **GIVEN** 20 units dispatched from Hospital A
- **WHEN** Hospital B receives 20
- **THEN** B has 20 more and nothing is in transit

### Scenario: short

- **GIVEN** 20 dispatched
- **WHEN** 18 are received
- **THEN** the difference of 2 is flagged
