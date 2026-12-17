title: Re-triage intervals
description: ESI 1 and 2 never go to the waiting room; until a physician takes them, ESI 2 is reassessed every 15 min, ESI 3 every 60, ESI 4 every 120, ESI 5 every 180.
components: hospital-backend
---
## Purpose

A waiting patient can deteriorate. Reassessment at fixed intervals catches it.

## Rule

- ESI 1 and ESI 2 patients are never placed in the waiting room.
- Until a @actor:physician starts their assessment, a patient must be reassessed at least every:

| ESI | Interval |
|---|---|
| 2 | 15 minutes |
| 3 | 60 minutes |
| 4 | 120 minutes |
| 5 | 180 minutes |

- While mass-casualty mode is on, these intervals are suspended.

## Scenarios

### Scenario: ESI 2 not sent to waiting room

- **GIVEN** a patient just triaged as ESI 2
- **WHEN** the @actor:triage-nurse looks for a location
- **THEN** the waiting room is not offered

### Scenario: ESI 3 interval

- **GIVEN** an ESI 3 patient last assessed 60 minutes ago and not yet taken by a physician
- **WHEN** the interval elapses
- **THEN** the patient is due for re-triage

### Scenario: interval stops at assessment

- **GIVEN** an ESI 4 patient whose assessment a @actor:physician started 10 minutes after triage
- **WHEN** 120 minutes pass
- **THEN** no re-triage is due

### Scenario: suspended in mass-casualty mode

- **GIVEN** mass-casualty mode on and an ESI 3 patient triaged 90 minutes ago
- **WHEN** the board is checked
- **THEN** no re-triage is due
