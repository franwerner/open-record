title: Export sentinel events
description: Each month the patient safety officer produces the sentinel events export (PDF and CSV) for the Superintendencia de Salud and records its manual submission.
components: hospital-backend staff-web
initiated-by: patient-safety-officer
---
## Purpose

Sentinel events are reported to the health authority. In phase 1 this is a monthly export submitted by hand by the @actor:patient-safety-officer.

## Main flow

1. The @actor:patient-safety-officer chooses the month.
2. The sentinel events of their hospital for that month are exported as PDF and CSV, without staff names.
3. After submitting them, they record the submission date and reference.

## Scenarios

### Scenario: export

- **GIVEN** two sentinel events in March
- **WHEN** the March export is produced
- **THEN** the PDF and CSV list both, without staff names

### Scenario: submission recorded

- **GIVEN** a produced export
- **WHEN** the @actor:patient-safety-officer records the submission
- **THEN** the month shows as submitted with date and reference
