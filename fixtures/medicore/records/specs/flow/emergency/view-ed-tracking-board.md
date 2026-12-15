title: View the ED tracking board
description: ED staff see every active patient with priority, wait time, status, box, physician and alerts, filterable by area.
components: hospital-backend staff-web
initiated-by: triage-nurse nurse physician resident-physician ed-charge-nurse
---
## Purpose

The board is how the ED sees itself: who is here, how sick, how long they have waited and what is overdue. It is used by the @actor:triage-nurse, @actor:nurse, @actor:physician, @actor:resident-physician and @actor:ed-charge-nurse.

## Main flow

1. The user opens the board for their hospital's ED, optionally filtered by area.
2. Each active visit shows: name, age, ESI or START category, chief complaint, status, box, responsible @actor:physician, time since arrival, and its alerts (re-triage due, long wait, long observation, boarding time).
3. Pre-arrivals show with their countdown. Patients are ordered as ed-queue-order describes.
4. The board updates by itself; nobody has to reload it.

## Edge cases

- In mass-casualty mode the board groups patients by START category.

## Scenarios

### Scenario: board content

- **GIVEN** an ESI 3 patient waiting 50 minutes and due for re-triage
- **WHEN** a @actor:nurse opens the board
- **THEN** the patient shows with ESI 3, status, 50 minutes and the re-triage alert

### Scenario: updates by itself

- **GIVEN** the board open on a screen
- **WHEN** a new arrival is registered
- **THEN** it appears without a reload

### Scenario: filtered by area

- **GIVEN** patients in the resuscitation and fast-track areas
- **WHEN** the @actor:physician filters by fast-track
- **THEN** only fast-track patients are shown
