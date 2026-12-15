title: Reprint a wristband
description: A nurse or admissions clerk reprints a patient's wristband with MRN and stay id barcode; every reprint is audited with a reason.
components: hospital-backend staff-web
initiated-by: nurse receptionist
---
## Purpose

Wristbands get lost or damaged. Every reprint is audited because a wrong wristband defeats bedside barcode checks.

## Main flow

1. The @actor:nurse or admissions @actor:receptionist chooses Reprint wristband for an admitted patient, with a reason.
2. A wristband with the barcode of MRN and stay id is printed, and the reprint is audited with who, when and why.

## Errors facing the actor

- No reason: "Give a reason for the reprint". Nothing is printed.

## Scenarios

### Scenario: reprinted

- **GIVEN** an admitted patient whose wristband is damaged
- **WHEN** the @actor:nurse reprints it with reason "damaged"
- **THEN** a wristband with MRN and stay id is printed and the reprint is audited

### Scenario: reason missing

- **GIVEN** an admitted patient
- **WHEN** the @actor:receptionist reprints without reason
- **THEN** the message "Give a reason for the reprint" is shown
