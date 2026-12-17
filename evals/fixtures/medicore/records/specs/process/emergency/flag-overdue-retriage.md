title: Flag overdue re-triage
description: Waiting patients past their re-triage interval are flagged on the tracking board until they are reassessed or taken by a physician.
components: hospital-backend
initiated-by: clock
---
## Purpose

Makes retriage-intervals visible: nobody has to remember who is due. Triggered by @actor:clock.

## Trigger

Every minute.

## Main flow

1. Every triaged visit not yet taken by a physician whose last assessment is older than its ESI interval is flagged "re-triage due" on the board.
2. The flag clears when the visit is re-triaged or a physician starts the assessment.

## Edge cases

- While mass-casualty mode is on, no visit is flagged.
- A visit already flagged is not flagged twice.

## Scenarios

### Scenario: ESI 2 overdue

- **GIVEN** an ESI 2 patient last assessed 16 minutes ago, not taken by a physician
- **WHEN** the job runs
- **THEN** the visit shows "re-triage due"

### Scenario: flag clears

- **GIVEN** a flagged ESI 4 patient
- **WHEN** the @actor:triage-nurse re-triages them
- **THEN** the flag clears

### Scenario: suspended in mass-casualty mode

- **GIVEN** mass-casualty mode on and an ESI 3 patient last assessed 90 minutes ago
- **WHEN** the job runs
- **THEN** no flag is shown
