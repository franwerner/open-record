title: Incident action lifecycle
description: An action is open until its owner marks it done; past its due date it is overdue.
components: hospital-backend
---
## Purpose

Tracks each improvement action of an action plan.

## States and transitions

- new → open (record-action-plan)
- open → overdue (its due date passes)
- open → done (complete-action by its owner)
- overdue → done (complete-action by its owner)

## Scenarios

### Scenario: done on time

- **GIVEN** an open action due Friday
- **WHEN** its owner completes it Thursday
- **THEN** it is done

### Scenario: overdue

- **GIVEN** an open action due yesterday
- **WHEN** the day passes
- **THEN** it is overdue
