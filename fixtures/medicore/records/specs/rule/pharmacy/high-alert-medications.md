title: High-alert medications
description: Insulin, heparin, concentrated potassium chloride, opioids and chemotherapy are high-alert: each administration needs an independent double check by a second nurse in MAR.
components: pharmacy medication-administration
---
## Purpose

Some drugs cause severe harm when given wrong. A second independent check catches what one person misses.

## Rule

- High-alert medications: insulin, heparin, concentrated potassium chloride, opioids and chemotherapy.
- They are marked high-alert on the order, the label and in MAR.
- Each administration needs an independent double check by a second @actor:nurse, who signs in MAR before the dose is recorded as given.

## Scenarios

### Scenario: double check required

- **GIVEN** an insulin dose due
- **WHEN** the @actor:nurse records it as given without a second check
- **THEN** it is not recorded

### Scenario: double checked

- **GIVEN** a heparin dose due
- **WHEN** a second @actor:nurse independently checks and signs
- **THEN** the dose can be recorded as given

### Scenario: not high-alert

- **GIVEN** a paracetamol dose
- **WHEN** the @actor:nurse records it as given
- **THEN** no second check is asked
