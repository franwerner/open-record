title: What the portal shows of the record
description: Patients see signed notes after 72 hours, plus problems, diagnoses, allergies, documents and results; mental health, HIV and genetic categories are hidden unless released through the him-officer; every access is logged and visible to the patient.
components: hospital-backend portal
---
## Purpose

Under Chile's Ley 20.584 patients may access their clinical record. Some information is better delivered in person first, and some categories need extra protection.

## Rule

- The @actor:patient, or a @actor:caregiver authorised in consent, sees in the portal: signed notes, problems, diagnoses, allergies, clinical documents and results.
- A signed note appears 72 hours after signing, so the clinician can talk to the patient first.
- A result appears once a physician has reviewed it, or 7 days after it was released, whichever comes first. Pathology, oncology and critical results appear only after review.
- Entries in the mental health, HIV and genetic categories are never shown in the portal, unless released on request through the @actor:him-officer.
- Drafts, notes entered-in-error and notes awaiting co-signature are not shown.
- Every portal access is logged, and the patient can see the log of who opened their record.

## Scenarios

### Scenario: note after 72 hours

- **GIVEN** a note signed 71 hours ago
- **WHEN** the @actor:patient opens their record
- **THEN** the note is not shown, and it is shown one hour later

### Scenario: sensitive category hidden

- **GIVEN** a signed note in the mental health category, signed 10 days ago
- **WHEN** the @actor:patient opens their record
- **THEN** the note is not shown

### Scenario: released sensitive note

- **GIVEN** a mental health note released through the @actor:him-officer
- **WHEN** the @actor:patient opens their record
- **THEN** the note is shown

### Scenario: allergies visible

- **GIVEN** a confirmed penicillin allergy
- **WHEN** the @actor:caregiver authorised for the patient opens the record
- **THEN** the allergy is shown
