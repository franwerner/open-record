title: Receive intraoperative drugs
description: Drugs recorded by the anesthesiologist in the anesthesia record are published by surgery and shown on the patient's MAR timeline.
components: medication-administration surgery
initiated-by: clock
---
## Purpose

Intraoperative drugs are recorded by the @actor:anesthesiologist in surgery's anesthesia record, not in MAR; MAR still has to show them so ward staff know what the patient received. Recorded as initiated by @actor:clock; the actual trigger is the internal event below.

## Trigger

`intraoperative-drug-recorded` published by surgery.

## Main flow

1. The drug, dose, route, time and @actor:anesthesiologist are added to the patient's MAR timeline, marked as from the anesthesia record.
2. They count towards PRN intervals and daily maximums for the same drug.

## Edge cases

- The same event twice adds one entry.
- A correction in the anesthesia record replaces the entry.

## Scenarios

### Scenario: shown on MAR

- **GIVEN** a patient given 100 mcg fentanyl in the OR at 09:30
- **WHEN** surgery publishes it
- **THEN** it shows on the MAR timeline at 09:30, from the anesthesia record

### Scenario: counts for PRN

- **GIVEN** 1 g paracetamol given in the OR at 09:00 and a ward PRN every 6 h
- **WHEN** the @actor:nurse tries a PRN dose at 12:00
- **THEN** it is refused until 15:00
