title: Confirm imaging safety checks
description: Before the study, the radiology technician confirms in MediCore the safety checks the ordering physician answered.
components: hospital-backend staff-web
initiated-by: radiology-technician
---
## Purpose

The answers given at ordering may be outdated by the time of the study. The @actor:radiology-technician confirms them with the patient present.

## Main flow

1. The @actor:radiology-technician opens the imaging order and sees the answers to the applicable imaging-safety-checks.
2. They confirm each one, or record a changed answer.
3. The order is marked safety-confirmed, with who and when.

## Branches

- **[2] a changed answer raises a risk** (new allergy, pregnancy, implant): the order is held and the ordering clinician is notified.

## Scenarios

### Scenario: confirmed

- **GIVEN** an MRI order with the implant checklist answered "no implants"
- **WHEN** the @actor:radiology-technician confirms it with the patient
- **THEN** the order is safety-confirmed

### Scenario: implant found

- **GIVEN** an MRI order answered "no implants"
- **WHEN** the patient reports a pacemaker
- **THEN** the order is held and the ordering clinician is notified
