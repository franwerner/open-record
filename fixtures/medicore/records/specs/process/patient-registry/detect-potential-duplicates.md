title: Detect potential duplicates
description: On every registration or demographic change, candidate duplicates are queued for the him-officer; nothing is merged automatically.
components: patient-registry
initiated-by: clock
---
## Purpose

Duplicates nobody notices split a patient's history. The registry looks for them on every change and hands candidates to the @actor:him-officer. Recorded as initiated by @actor:clock; the actual trigger is the internal event below.

## Trigger

`patient-registered` or `demographics-updated` published by patient-registry.

## Main flow

1. The changed record is compared with every record that is not merged.
2. A pair is a candidate when it has the same date of birth, same sex and phonetically similar family and given names; or the same contact phone and a phonetically similar family name.
3. Each candidate pair becomes a "system-detected" item in the @actor:him-officer review queue. Nothing is merged automatically.

## Edge cases

- The same event delivered twice creates no second item.
- A pair already open in the queue gets no new item.
- A pair the @actor:him-officer dismissed as "not a duplicate" is never queued again.

## Scenarios

### Scenario: candidate queued

- **GIVEN** an active record for "Gómez, Ana", female, born 1975-03-10
- **WHEN** a record for "Gomes, Anna", female, born 1975-03-10 is registered
- **THEN** a system-detected item with both records appears in the queue and neither record changes

### Scenario: same phone

- **GIVEN** an active record for "Rodríguez" with phone 555-0101
- **WHEN** a record for "Rodrigues" with phone 555-0101 is registered
- **THEN** a system-detected item appears in the queue

### Scenario: event delivered twice

- **GIVEN** a `patient-registered` event that already produced a queue item
- **WHEN** the same event is delivered again
- **THEN** no second item is created

### Scenario: dismissed pair not requeued

- **GIVEN** a pair dismissed as "not a duplicate"
- **WHEN** one of them is updated
- **THEN** no item is queued for that pair
