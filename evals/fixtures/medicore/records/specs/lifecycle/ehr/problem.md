title: Problem lifecycle
description: A problem on the problem list is active until resolved; either can be marked entered-in-error.
components: hospital-backend
---
## Purpose

The problem list says what is wrong with the patient now and what was wrong before.

## States and transitions

- new → active (manage-problem-list adds it)
- active → resolved (a @actor:physician or @actor:resident-physician resolves it)
- active → entered-in-error (mark-entered-in-error)
- resolved → entered-in-error (mark-entered-in-error)

## Scenarios

### Scenario: resolved

- **GIVEN** an active problem
- **WHEN** a @actor:physician resolves it
- **THEN** it is resolved and stays in the history

### Scenario: resolved cannot be edited back

- **GIVEN** a resolved problem
- **WHEN** someone tries to make it active again
- **THEN** it stays resolved; a recurrence is added as a new problem
