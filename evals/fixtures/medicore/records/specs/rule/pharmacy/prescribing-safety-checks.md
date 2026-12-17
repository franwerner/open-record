title: Prescribing safety checks and overrides
description: Every prescription is checked for allergy, interactions, duplicate therapy, dose range, renal dosing and pregnancy; minor alerts are shown, moderate overridden by the prescriber, major overridden and reviewed by the pharmacist, contraindicated need the pharmacist's agreement.
components: hospital-backend
---
## Purpose

Most medication harm is foreseeable from data MediCore holds. Checks catch it at the moment of prescribing; the override policy keeps them from blocking necessary treatment.

## Rule

- Every prescription is checked against: the patient's allergies, drug-drug interactions, duplicate therapy, dose range, renal dosing using the latest eGFR, and pregnancy.
- Checks use the loaded FDB MedKnowledge release; local dose limits set by the P&T committee win over FDB.
- Each alert has a severity:

| Severity | What happens |
|---|---|
| Minor | shown only |
| Moderate | the prescriber overrides with a reason |
| Major | the prescriber overrides with a reason; the @actor:pharmacist reviews the override at verification |
| Contraindicated | the order cannot go active until a @actor:pharmacist agrees |

- An allergy alert follows the major rule.

## Scenarios

### Scenario: minor shown

- **GIVEN** a minor interaction
- **WHEN** a @actor:physician prescribes
- **THEN** the alert is shown and no reason is asked

### Scenario: moderate override

- **GIVEN** a moderate interaction
- **WHEN** the @actor:physician proceeds without a reason
- **THEN** the prescription is refused until a reason is given

### Scenario: major reviewed

- **GIVEN** a major interaction overridden with a reason
- **WHEN** the order reaches verification
- **THEN** the @actor:pharmacist sees the override and reason to review

### Scenario: contraindicated

- **GIVEN** a contraindicated combination
- **WHEN** a @actor:resident-physician signs the prescription with a reason
- **THEN** the order waits for the @actor:pharmacist agreement before it can go active

### Scenario: allergy

- **GIVEN** a confirmed penicillin allergy
- **WHEN** amoxicillin is prescribed
- **THEN** a major alert is shown and needs a reason

### Scenario: local limit wins

- **GIVEN** a P&T local maximum dose lower than the FDB maximum
- **WHEN** a dose between the two is prescribed
- **THEN** the dose-range alert fires
