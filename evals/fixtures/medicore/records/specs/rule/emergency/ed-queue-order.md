title: ED queue order
description: The tracking board and the physician queue order patients by triage priority, then by arrival time; ESI 1 is always first.
components: hospital-backend staff-web
---
## Purpose

Who is seen next must follow clinical priority, not who shouts loudest.

## Rule

- Patients waiting for a physician are ordered by ESI level (1 first, 5 last), then by arrival time, earliest first.
- While mass-casualty mode is on, START categories order the queue: red, then yellow, then green; black is not queued for a physician.
- A @actor:physician taking the next patient takes the first in this order for their area.

## Scenarios

### Scenario: priority before arrival

- **GIVEN** an ESI 4 patient who arrived at 10:00 and an ESI 2 patient who arrived at 10:30
- **WHEN** a @actor:physician takes the next patient
- **THEN** they get the ESI 2 patient

### Scenario: arrival breaks ties

- **GIVEN** two ESI 3 patients who arrived at 10:00 and 10:05
- **WHEN** a @actor:physician takes the next patient
- **THEN** they get the patient who arrived at 10:00

### Scenario: START order in mass-casualty mode

- **GIVEN** mass-casualty mode on, with a yellow patient who arrived first and a red patient who arrived second
- **WHEN** a @actor:physician takes the next patient
- **THEN** they get the red patient
