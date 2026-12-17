title: Upload a clinical document
description: Clinical staff and receptionists upload PDF, JPEG, PNG or TIFF files up to 25 MB to a patient's record, classified by type.
components: hospital-backend staff-web
initiated-by: physician resident-physician nurse pharmacist receptionist
---
## Purpose

Scanned paper, outside reports and images belong in the record. Any clinical role (@actor:physician, @actor:resident-physician, @actor:nurse, @actor:pharmacist) and the @actor:receptionist, for scans, can add them.

## Main flow

1. The user chooses the patient, a document type, the document date, the category (including the sensitive categories mental health, HIV and genetic) and, optionally, the encounter, and uploads the file.
2. The document appears on the patient timeline with its type, date and uploader.

## Edge cases

- Accepted formats: PDF, JPEG, PNG, TIFF. Maximum size 25 MB; a 25 MB file is accepted.

## Errors facing the actor

- Other format: "Accepted formats: PDF, JPEG, PNG, TIFF". Nothing is uploaded.
- Over 25 MB: "Maximum size is 25 MB". Nothing is uploaded.
- No document type: "Choose the document type". Nothing is uploaded.

## Scenarios

### Scenario: scan uploaded

- **GIVEN** a scanned external cardiology report as PDF of 3 MB
- **WHEN** the @actor:receptionist uploads it as "external report"
- **THEN** it appears on the patient timeline

### Scenario: too large

- **GIVEN** a 26 MB TIFF
- **WHEN** a @actor:nurse uploads it
- **THEN** the message "Maximum size is 25 MB" is shown

### Scenario: wrong format

- **GIVEN** a DOCX file
- **WHEN** a @actor:physician uploads it
- **THEN** the message "Accepted formats: PDF, JPEG, PNG, TIFF" is shown
