title: Schedule a surgical case
description: The OR scheduler gives a case a room, date and start time within the rules; elective cases create the elective admission and any ICU bed request in inpatient; after the 14:00 freeze only the OR scheduler changes the next day.
components: surgery inpatient staff-web
initiated-by: or-scheduler
---
## Purpose

The @actor:or-scheduler turns requests into a feasible OR list.

## Main flow

1. The @actor:or-scheduler picks a requested case and a room, date and start time.
2. The system checks: the slot is in the requesting service's block or the general pool, the room fits the case (equipment), and the @actor:surgeon has no overlapping case.
3. The case is scheduled and `case-scheduled` is published. For an elective case needing admission, inpatient creates a pre-admission for that date from the event, with an ICU bed request when asked for.

## Branches

- **[1] rescheduling a postponed case**: same steps; the previous pre-admission is moved.
- **[1] changes to the next day after the 14:00 freeze**: only the @actor:or-scheduler can make them, and they are highlighted on the next-day list.

## Errors facing the actor

- Slot in another service's block: "Block belongs to <service>". Nothing is scheduled.
- Surgeon overlap: "<surgeon> has another case at <time>". Nothing is scheduled.

## Scenarios

### Scenario: elective scheduled

- **GIVEN** a requested knee replacement and orthopedics' Tuesday block
- **WHEN** the @actor:or-scheduler schedules it Tuesday 08:00 in OR 3
- **THEN** the case is scheduled and a pre-admission exists for Tuesday

### Scenario: ICU requested

- **GIVEN** a case requesting ICU afterwards
- **WHEN** it is scheduled
- **THEN** the pre-admission carries an ICU bed request

### Scenario: wrong block

- **GIVEN** a cardiology block
- **WHEN** an orthopedic case is placed in it
- **THEN** the message "Block belongs to cardiology" is shown
