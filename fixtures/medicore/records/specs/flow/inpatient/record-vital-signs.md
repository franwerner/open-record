title: Record vital signs
description: A nurse records vital signs with pain (and Glasgow for neuro patients) on nurse-mobile or staff-web; NEWS2 is computed and escalated.
components: hospital-backend nurse-mobile staff-web
initiated-by: nurse
---
## Purpose

Vital signs are the main signal of deterioration on the ward. The @actor:nurse records them; NEWS2 does the escalation.

## Main flow

1. The @actor:nurse records respiratory rate, oxygen saturation, supplemental oxygen, blood pressure, heart rate, level of consciousness, temperature and pain 0-10, plus Glasgow for neuro patients.
2. NEWS2 is computed and shown with the entry; escalation follows news2-escalation.
3. The next vitals due time is set from the frequency set for the patient.

## Errors facing the actor

- A required value missing: "Required: <list of missing values>". Nothing is saved.
- A value outside physical limits (for example oxygen saturation over 100): "<value> is not possible for <parameter>". Nothing is saved.

## Scenarios

### Scenario: vitals recorded

- **GIVEN** an admitted patient
- **WHEN** the @actor:nurse records a complete set with pain 3
- **THEN** the entry is saved with its NEWS2 score

### Scenario: escalation

- **GIVEN** an admitted patient
- **WHEN** the @actor:nurse records vitals giving NEWS2 7
- **THEN** the rapid-response alert and the physician alert are raised

### Scenario: impossible value

- **GIVEN** an admitted patient
- **WHEN** the @actor:nurse enters oxygen saturation 104
- **THEN** the message "104 is not possible for oxygen saturation" is shown
