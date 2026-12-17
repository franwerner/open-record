title: Default vital-signs frequency
description: Unless a physician sets otherwise, vitals are due every 4 hours in the first 24 hours after admission, then every 8 hours on wards, and every hour in ICU.
components: hospital-backend
---
## Purpose

Overdue vitals can only be flagged if every patient has a frequency, set or default.

## Rule

| Situation | Default frequency |
|---|---|
| ICU | every 1 hour |
| Ward, first 24 hours after admission | every 4 hours |
| Ward, after the first 24 hours | every 8 hours |

- A frequency set for the patient by a @actor:physician replaces the default.

## Scenarios

### Scenario: just admitted

- **GIVEN** a ward patient admitted 10 hours ago with no frequency set
- **WHEN** their next vitals are scheduled
- **THEN** they are due 4 hours after the last

### Scenario: after first day

- **GIVEN** a ward patient admitted 30 hours ago with no frequency set
- **WHEN** their next vitals are scheduled
- **THEN** they are due 8 hours after the last

### Scenario: ICU

- **GIVEN** an ICU patient with no frequency set
- **WHEN** their next vitals are scheduled
- **THEN** they are due 1 hour after the last

### Scenario: physician frequency wins

- **GIVEN** a ward patient with a frequency of every 2 hours set by a @actor:physician
- **WHEN** their next vitals are scheduled
- **THEN** they are due 2 hours after the last
