title: Flag a suspected duplicate
description: A receptionist flags two records as a suspected duplicate with a note; the pair goes to the him-officer review queue and nothing changes.
components: hospital-backend staff-web
initiated-by: receptionist
---
## Purpose

Front-desk staff often notice duplicates first, but only the @actor:him-officer may merge. The @actor:receptionist hands the suspicion over without changing either record.

## Main flow

1. The @actor:receptionist selects two records and writes a note explaining the suspicion.
2. The pair is placed in the @actor:him-officer review queue. Neither record changes.

## Edge cases

- If the same pair is already open in the queue, the note is added to the existing item and no second item is created.

## Errors facing the actor

- No note: "Explain why you think these are the same person". Nothing is queued.
- The same record selected twice, or a record already merged: "Choose two different active or provisional records".

## Scenarios

### Scenario: duplicate flagged

- **GIVEN** two active records
- **WHEN** the @actor:receptionist flags them with a note
- **THEN** an item with both records and the note appears in the @actor:him-officer queue and neither record changes

### Scenario: same pair flagged twice

- **GIVEN** a pair already open in the queue
- **WHEN** another @actor:receptionist flags the same pair with a note
- **THEN** the note is added to the existing item and the queue still holds one item for the pair

### Scenario: note missing

- **GIVEN** two active records
- **WHEN** the @actor:receptionist flags them without a note
- **THEN** the message "Explain why you think these are the same person" is shown and nothing is queued
