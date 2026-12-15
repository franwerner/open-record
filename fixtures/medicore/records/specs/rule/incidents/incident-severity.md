title: Incident severity
description: Severity uses the WHO classes; the reporter suggests one, the patient safety officer sets it; severe or death alerts the medical director within 1 hour; moderate, severe or death need open disclosure before closing.
components: hospital-backend
---
## Purpose

Severity decides how fast and how deep the response is.

## Rule

- Classes: no harm, mild, moderate, severe, death (WHO).
- The reporter suggests a severity; the @actor:patient-safety-officer sets the final one at review and can change it later, with a reason.
- Severe or death: the hospital's medical director receives a clinical alert (push and in-app) within 1 hour of that severity being set or suggested.
- Moderate, severe or death: open disclosure to the patient or family must be recorded before the incident can be closed.

## Scenarios

### Scenario: severe suggested

- **GIVEN** a report with suggested severity severe
- **WHEN** it is submitted
- **THEN** the medical director is alerted within 1 hour

### Scenario: disclosure required

- **GIVEN** a moderate incident with all actions done and no disclosure recorded
- **WHEN** the @actor:patient-safety-officer tries to close it
- **THEN** closing is refused until disclosure is recorded

### Scenario: mild

- **GIVEN** a mild incident with all actions done
- **WHEN** it is closed
- **THEN** no disclosure is required
