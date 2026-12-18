title: Order status
description: Order lifecycle.
components: api
---
## Purpose

An order's lifecycle.

## States and transitions

- pending → paid (the payment is confirmed)

## Scenarios

### Scenario: Cancelled by the buyer

- **GIVEN** a pending order
- **WHEN** the buyer cancels it
- **THEN** it moves to cancelled
