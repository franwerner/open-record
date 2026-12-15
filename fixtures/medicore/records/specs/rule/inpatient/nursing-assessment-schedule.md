title: Nursing assessment schedule
description: Braden and Downton at admission and every 72 hours; Glasgow for neuro patients; pain on a 0-10 scale with every vitals entry.
components: hospital-backend nurse-mobile
---
## Purpose

Pressure-ulcer and fall risk, neurological state and pain must be measured on a fixed schedule, not when someone remembers.

## Rule

| Assessment | When |
|---|---|
| Braden (pressure ulcers) | at admission, then every 72 hours |
| Downton (falls) | at admission, then every 72 hours |
| Glasgow coma scale | for neuro patients, with every vitals entry |
| Pain, 0-10 | with every vitals entry |

## Scenarios

### Scenario: due at admission

- **GIVEN** a patient just admitted
- **WHEN** the admission nursing assessment is opened
- **THEN** Braden and Downton are required

### Scenario: due after 72 hours

- **GIVEN** a Braden assessment 72 hours ago
- **WHEN** 72 hours have passed
- **THEN** a new Braden assessment is due

### Scenario: pain with vitals

- **GIVEN** an inpatient
- **WHEN** a @actor:nurse records vital signs without a pain score
- **THEN** the entry is not complete until pain 0-10 is recorded

### Scenario: Glasgow for neuro patient

- **GIVEN** a neuro patient
- **WHEN** a @actor:nurse records vital signs
- **THEN** a Glasgow score is required
