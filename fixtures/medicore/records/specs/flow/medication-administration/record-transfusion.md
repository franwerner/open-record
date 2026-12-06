title: Record a blood transfusion
description: A transfusion is recorded in MAR with the blood unit scanned (ISBT 128) and a two-person bedside check; the blood bank itself stays in its current system.
components: medication-administration nurse-mobile staff-web
initiated-by: nurse anesthesiologist
---
## Purpose

The blood bank (cross-match, unit stock) stays outside MediCore in phase 1, but every transfusion is recorded at the bedside with the strictest identity check. Recorded by the @actor:nurse, or the @actor:anesthesiologist in the OR.

## Main flow

1. The user scans the patient's wristband and the blood unit's ISBT 128 barcode (unit number, product, blood group, expiry).
2. A second person performs the bedside check and signs with their own PIN on the same device.
3. The user records start time, vitals before, and later end time, volume and any reaction.

## Errors facing the actor

- No second person: "A second person must check this unit". Nothing is recorded.
- Expired unit: "This unit is expired". Nothing is recorded.

## Scenarios

### Scenario: transfusion recorded

- **GIVEN** an inpatient and a red cell unit
- **WHEN** the @actor:nurse scans both, a second @actor:nurse checks and signs, and the transfusion is started and ended
- **THEN** unit number, product, times, volume and both identities are recorded

### Scenario: no second check

- **GIVEN** a scanned unit
- **WHEN** the @actor:nurse starts without a second person
- **THEN** the message "A second person must check this unit" is shown
