title: Record open disclosure
description: For moderate, severe or death incidents, the patient safety officer records the disclosure to the patient or family: date, who disclosed, to whom, and a short note.
components: hospital-backend staff-web
initiated-by: patient-safety-officer
---
## Purpose

Patients and families have the right to know when care harmed them. The @actor:patient-safety-officer records that it was disclosed.

## Main flow

1. The @actor:patient-safety-officer records the date, the person who disclosed, to whom (the patient or a named family member), and a short note of what was said.

## Errors facing the actor

- Any of the four missing: "Required: <list of missing fields>". Nothing is saved.

## Scenarios

### Scenario: recorded

- **GIVEN** a severe incident
- **WHEN** the @actor:patient-safety-officer records the disclosure by the treating physician to the patient's daughter
- **THEN** the disclosure is on the incident and closing is no longer blocked by it

### Scenario: incomplete

- **GIVEN** a disclosure without note
- **WHEN** it is saved
- **THEN** the message "Required: note" is shown
