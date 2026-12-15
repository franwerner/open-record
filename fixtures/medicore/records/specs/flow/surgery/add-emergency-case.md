title: Add an emergency or urgent case
description: The OR scheduler inserts an emergency, urgent or priority case into the day's list, displacing elective cases when needed; displaced cases are postponed or moved.
components: hospital-backend staff-web
initiated-by: or-scheduler
---
## Purpose

Emergencies cannot wait for a block. The @actor:or-scheduler fits them in by urgency.

## Main flow

1. The @actor:or-scheduler picks a requested emergency, urgent or priority case and the first room that can take it within its target.
2. If an elective case must move, it is moved later or postponed, and its @actor:surgeon is notified.
3. The case is scheduled and the OR board shows it.

## Scenarios

### Scenario: emergency inserted

- **GIVEN** an emergency laparotomy requested now and OR 2 running an elective list
- **WHEN** the @actor:or-scheduler inserts it next in OR 2
- **THEN** it is scheduled next and the following elective case moves later with its @actor:surgeon notified

### Scenario: elective postponed

- **GIVEN** an inserted urgent case pushing an elective case past the room's day
- **WHEN** it is inserted
- **THEN** the elective case is postponed and its @actor:surgeon notified
