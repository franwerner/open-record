title: Case readiness
description: A patient enters the OR only with a valid pre-anesthetic assessment (when an anesthesiologist is involved), a valid consent for the procedure, the site marked when laterality applies, and fasting confirmed; emergencies are exempt with a reason.
components: hospital-backend
---
## Purpose

Most wrong-site, wrong-patient and unsafe-anesthesia events are prevented before the patient enters the room.

## Rule

A patient can enter the OR for a case only when all of these hold:

- **Pre-anesthetic assessment**, for every case with an @actor:anesthesiologist: done within the last 30 days and not invalidated by the @actor:anesthesiologist marking a clinical change. Not required for procedures under local anesthesia by the @actor:surgeon alone.
- **Consent**: a valid consent for the procedure exists in the consent component.
- **Site marking**: recorded for procedures with laterality.
- **Fasting**: confirmed by the @actor:nurse, when anesthesia other than local is planned.

Emergency cases are exempt; the exemption is recorded with a reason.

## Scenarios

### Scenario: all met

- **GIVEN** a case with assessment 10 days ago, consent, marked site and fasting confirmed
- **WHEN** the patient is brought to the OR
- **THEN** entry is allowed

### Scenario: assessment too old

- **GIVEN** a case with its assessment done 31 days ago
- **WHEN** the patient is brought to the OR
- **THEN** entry is refused naming the expired assessment

### Scenario: local anesthesia

- **GIVEN** a procedure under local anesthesia by the @actor:surgeon alone, with consent
- **WHEN** the patient enters
- **THEN** no pre-anesthetic assessment is required

### Scenario: no consent

- **GIVEN** a case without valid consent
- **WHEN** the patient is brought to the OR
- **THEN** entry is refused naming the missing consent

### Scenario: emergency exemption

- **GIVEN** an emergency case without assessment
- **WHEN** the @actor:anesthesiologist records the exemption with a reason
- **THEN** entry is allowed
