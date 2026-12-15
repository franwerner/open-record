title: Build a rota
description: The hr-scheduler builds a unit's monthly rota, assigning staff to shifts with credential, membership, labour-limit and coverage checks.
components: hospital-backend staff-web
initiated-by: hr-scheduler
---
## Purpose

The monthly rota is the plan of who works when. Built by the @actor:hr-scheduler.

## Main flow

1. The @actor:hr-scheduler opens a draft rota for a unit and month.
2. They assign staff to shifts; each assignment is checked against credentialed-shifts-only and rota-labour-limits.
3. The rota shows coverage per shift against minimum-coverage.

## Errors facing the actor

- A hard-stop limit or missing credential: named ("Rest after residency is less than 24 h", "No valid ACLS on that date"). The assignment is refused.
- A warning (more than 60 h a week, clinic overlap): shown; the assignment needs a reason.

## Scenarios

### Scenario: assignment

- **GIVEN** a draft for 3B in March
- **WHEN** the @actor:hr-scheduler assigns a credentialed nurse to 10 shifts within the limits
- **THEN** they are on the draft and coverage updates

### Scenario: refused

- **GIVEN** a nurse already on a night shift ending 08:00 on the 5th
- **WHEN** they are assigned a day shift starting 08:00 on the 5th
- **THEN** it is refused for insufficient rest
