title: Identify an unidentified patient
description: A receptionist resolves a provisional record: it becomes active, or is merged at once into the existing record, with him-officer review within 72 hours.
components: patient-registry staff-web
initiated-by: receptionist
---
## Purpose

Once an unidentified person is identified, their care must continue on one record. The @actor:receptionist resolves the provisional record either into a new active identity or into the record the person already has.

## Main flow

1. The @actor:receptionist opens a provisional record and searches for the person's real identity, as search-patient describes.
2. No existing record matches: the @actor:receptionist completes the citizen or foreigner data, with the same national ID check and identity rule as register-patient, and the record becomes active. `demographics-updated` is published.

## Branches

- **[2] an existing record matches**: the @actor:receptionist merges the provisional record into the existing one. Everything recorded on the provisional record is re-pointed to the existing record, the provisional record becomes merged and `patients-merged` is published. The merge is placed in the @actor:him-officer review queue, to be reviewed within 72 hours; the @actor:him-officer can unmerge it.

## Edge cases

- This is the only merge a @actor:receptionist can perform. Merging two records neither of which is provisional is reserved to the @actor:him-officer.

## Errors facing the actor

- The record opened is not provisional: the identify action is not offered.
- Completing the data would duplicate an existing national ID: the existing record is shown and the @actor:receptionist is offered to merge into it instead.

## Scenarios

### Scenario: identified as a new person

- **GIVEN** a provisional record and no existing record for the person
- **WHEN** the @actor:receptionist completes the citizen data
- **THEN** the record becomes active, keeping its MRN, and `demographics-updated` is published

### Scenario: identified as an existing patient

- **GIVEN** a provisional record with an order and an active record for the same person
- **WHEN** the @actor:receptionist merges the provisional record into the active one
- **THEN** the order is on the active record, the provisional record is merged, `patients-merged` is published and a review item appears in the @actor:him-officer queue

### Scenario: national ID already exists when completing data

- **GIVEN** a provisional record and an active record with national ID N
- **WHEN** the @actor:receptionist enters national ID N to complete the provisional record
- **THEN** the existing record is shown and the @actor:receptionist is offered to merge into it

### Scenario: receptionist cannot merge two active records

- **GIVEN** two active records
- **WHEN** the @actor:receptionist looks for a merge action
- **THEN** none is offered
