title: View the patient timeline
description: Clinicians see every encounter, note, diagnosis, vitals entry, document and result of a patient across the network, in clinical-time order, filterable.
components: hospital-backend staff-web
initiated-by: physician resident-physician nurse pharmacist
---
## Purpose

One place to see a patient's history across the 4 hospitals and 20 clinics. Used by the @actor:physician, @actor:resident-physician, @actor:nurse and @actor:pharmacist.

## Main flow

1. The user opens a patient's timeline.
2. Encounters, notes, diagnoses, vitals, documents and results from every site are shown in clinical-time order, newest first, with markers for drafts of their own, notes awaiting co-signature, downtime entries and entries in error.
3. The user filters by type, date range and site.

## Scenarios

### Scenario: across sites

- **GIVEN** a patient seen in the ED of Hospital A and a clinic B
- **WHEN** a @actor:physician opens the timeline
- **THEN** both encounters and their notes are shown

### Scenario: filtered

- **GIVEN** a long timeline
- **WHEN** a @actor:nurse filters by documents in the last year
- **THEN** only documents dated in the last year are shown

### Scenario: clinical order

- **GIVEN** a downtime entry with clinical time 03:10 entered at 05:00
- **WHEN** the timeline is opened
- **THEN** it is placed at 03:10 and marked as a downtime entry
