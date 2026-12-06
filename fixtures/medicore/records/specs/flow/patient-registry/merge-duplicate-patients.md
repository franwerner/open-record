title: Merge duplicate patients
description: The him-officer merges two records of the same person into a chosen survivor; all data is re-pointed and the other record becomes merged.
components: patient-registry staff-web
initiated-by: him-officer
---
## Purpose

Duplicate records split a person's history and are a patient-safety risk. The @actor:him-officer combines them into one surviving record.

## Main flow

1. The @actor:him-officer opens a review queue item, or selects two records, and sees them side by side.
2. The @actor:him-officer picks the surviving record and chooses, field by field, which demographic values survive.
3. The @actor:him-officer confirms. All encounters, notes, orders, appointments, prescriptions and charges are re-pointed to the survivor, the other record becomes merged, `patients-merged` is published and the queue item, if any, is closed.

## Branches

- **[1] the queue item is a merge done at identification**: the @actor:him-officer either confirms it, closing the item, or unmerges it as unmerge-patients describes.

## Errors facing the actor

- The two records carry different verified national IDs: "These records belong to different people". Nothing is merged.
- Either record is already merged: "Record already merged into <MRN>". Nothing is merged.

## Scenarios

### Scenario: two records merged

- **GIVEN** two active records of the same person, one with an appointment and one with a lab order
- **WHEN** the @actor:him-officer picks the first as survivor and confirms
- **THEN** both the appointment and the lab order are on the survivor, the other record is merged and `patients-merged` is published

### Scenario: field-by-field choice

- **GIVEN** two records with different addresses
- **WHEN** the @actor:him-officer keeps the address of the non-surviving record
- **THEN** the survivor carries that address after the merge

### Scenario: identification merge confirmed

- **GIVEN** a review item for a merge done at identification
- **WHEN** the @actor:him-officer confirms it
- **THEN** the item is closed and the merge stands

### Scenario: different verified national IDs

- **GIVEN** two records with different verified national IDs
- **WHEN** the @actor:him-officer tries to merge them
- **THEN** the message "These records belong to different people" is shown and nothing is merged

### Scenario: already merged record

- **GIVEN** a record already merged into MRN Y
- **WHEN** the @actor:him-officer selects it for a merge
- **THEN** the message "Record already merged into Y" is shown and nothing is merged
