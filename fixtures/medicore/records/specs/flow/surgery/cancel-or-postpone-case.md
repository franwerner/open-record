title: Cancel or postpone a case
description: The surgeon or OR scheduler cancels or postpones a case before incision with a coded reason; same-day cancellations are marked; the linked pre-admission follows.
components: surgery inpatient staff-web
initiated-by: surgeon or-scheduler
---
## Purpose

Cancellations waste OR time; their reasons are tracked to reduce them. Done by the @actor:surgeon or @actor:or-scheduler.

## Main flow

1. The user cancels or postpones a case not yet in surgery, with a coded reason (patient unfit, patient did not attend, no bed, overrun, equipment, emergency displaced, other).
2. A cancellation on the day of surgery is marked same-day.
3. `case-cancelled` or `case-postponed` is published; inpatient cancels the linked pre-admission. A postponed case keeps its request for rescheduling.

## Errors facing the actor

- No reason: "Choose a reason". Nothing changes.
- Case already in surgery: the action is not offered.

## Scenarios

### Scenario: same-day cancellation

- **GIVEN** a case scheduled today
- **WHEN** the @actor:or-scheduler cancels it for "no bed"
- **THEN** it is cancelled, marked same-day, and its pre-admission is cancelled

### Scenario: postponed

- **GIVEN** a case scheduled next week
- **WHEN** the @actor:surgeon postpones it with reason "patient unfit"
- **THEN** it is postponed and awaits rescheduling
