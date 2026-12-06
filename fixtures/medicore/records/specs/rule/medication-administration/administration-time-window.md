title: Administration time window
description: Routine doses are on time within 60 minutes of due, time-critical drugs within 30 minutes; overdue doses become missed 2 hours after due, 1 hour for time-critical drugs.
components: medication-administration
---
## Purpose

Defines on time, overdue and missed, so alerts and the five-rights time check mean the same everywhere.

## Rule

| | Routine | Time-critical |
|---|---|---|
| On time | due time ± 60 minutes | due time ± 30 minutes |
| Missed | 2 hours after due time | 1 hour after due time |

- Time-critical drugs (for example antibiotics, insulin, anticoagulants, Parkinson's drugs, antiepileptics) are listed by the P&T committee.
- Between the end of the on-time window and missed, a dose is overdue.

## Scenarios

### Scenario: routine on time

- **GIVEN** a routine dose due at 14:00
- **WHEN** it is given at 14:55
- **THEN** it is on time

### Scenario: time-critical overdue

- **GIVEN** an antibiotic due at 14:00
- **WHEN** it is 14:31 and the dose is not given
- **THEN** it is overdue

### Scenario: time-critical missed

- **GIVEN** an antibiotic due at 14:00, not given
- **WHEN** it is 15:00
- **THEN** it is missed

### Scenario: routine missed

- **GIVEN** a routine dose due at 14:00, not given
- **WHEN** it is 16:00
- **THEN** it is missed
