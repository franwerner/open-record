title: Pre-anesthetic assessment
description: The anesthesiologist records ASA class, airway, risks, fasting instructions and fit or unfit; it is valid 30 days unless marked invalid by a clinical change.
components: hospital-backend staff-web
initiated-by: anesthesiologist
---
## Purpose

The @actor:anesthesiologist decides before the day whether the patient can safely be anesthetised.

## Main flow

1. The @actor:anesthesiologist records ASA class, airway assessment, relevant history and risks, anesthesia plan, fasting instructions, and fit or unfit.
2. The assessment is valid for 30 days for the patient's cases.

## Branches

- **[2] a clinical change**: the @actor:anesthesiologist marks the assessment invalid; a new one is required.
- **[1] unfit**: the case cannot become ready; the @actor:surgeon and @actor:or-scheduler are notified.

## Scenarios

### Scenario: fit

- **GIVEN** a scheduled elective case
- **WHEN** the @actor:anesthesiologist records ASA II, fit
- **THEN** the assessment is valid for 30 days

### Scenario: clinical change

- **GIVEN** a valid assessment
- **WHEN** the patient develops pneumonia and the @actor:anesthesiologist marks it invalid
- **THEN** the case is no longer ready

### Scenario: unfit

- **GIVEN** a scheduled case
- **WHEN** the @actor:anesthesiologist records unfit
- **THEN** the @actor:surgeon and @actor:or-scheduler are notified
