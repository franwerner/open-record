title: See who opened one's record
description: A patient sees in the portal the log of who opened their record, when and from which role.
components: ehr portal access-control
initiated-by: patient caregiver
---
## Purpose

Patients can check who has looked at their record. The @actor:patient, or a @actor:caregiver authorised in consent, sees the log.

## Main flow

1. The @actor:patient or @actor:caregiver opens "Who saw my record" in the portal.
2. Each access is listed with date and time, the person's name and role, and the site.

## Scenarios

### Scenario: log shown

- **GIVEN** a @actor:nurse on ward 3B opened the patient's record yesterday at 10:00
- **WHEN** the @actor:patient opens "Who saw my record"
- **THEN** the access is listed with time, name, role nurse and the site

### Scenario: own portal accesses

- **GIVEN** the @actor:caregiver opened the record this morning
- **WHEN** the @actor:patient opens the log
- **THEN** the @actor:caregiver access is listed
