title: Replenishment lifecycle
description: A sub-stock replenishment is requested (daily list, urgent request or empty OR bin), picked and delivered.
components: hospital-backend
---
## Purpose

Tracks each top-up of a ward or OR sub-stock.

## States and transitions

- new → requested (the 10:00 daily below-par list, an urgent request, or an empty OR bin scan)
- requested → picked (the @actor:warehouse-clerk picks it at the central warehouse)
- picked → delivered (received at the sub-stock; stock moves)
- requested → cancelled (no longer needed)

## Scenarios

### Scenario: delivered

- **GIVEN** a requested top-up for 3B
- **WHEN** it is picked and delivered
- **THEN** 3B stock increases and central stock decreases

### Scenario: delivered is final

- **GIVEN** a delivered top-up
- **WHEN** someone tries to cancel it
- **THEN** it stays delivered
