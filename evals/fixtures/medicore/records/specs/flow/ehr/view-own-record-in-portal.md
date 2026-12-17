title: View one's own record in the portal
description: A patient, or an authorised caregiver, views the record in the portal as portal-record-visibility allows; the access is logged.
components: hospital-backend portal
initiated-by: patient caregiver
---
## Purpose

Patients have the right to access their clinical record. The @actor:patient, or a @actor:caregiver authorised in consent, reads it in the portal.

## Main flow

1. The @actor:patient or @actor:caregiver opens the record section of the portal.
2. They see signed notes older than 72 hours, problems, diagnoses, allergies, documents and results, excluding hidden sensitive categories.
3. The access is logged.

## Branches

- **[1] a @actor:caregiver without authority for this patient in consent**: the record is not shown.

## Scenarios

### Scenario: patient views record

- **GIVEN** a @actor:patient with a note signed 4 days ago and one signed yesterday
- **WHEN** they open their record
- **THEN** the 4-day-old note is shown, yesterday's is not, and the access is logged

### Scenario: unauthorised caregiver

- **GIVEN** a @actor:caregiver linked but without authority in consent
- **WHEN** they open the patient's record
- **THEN** nothing is shown
