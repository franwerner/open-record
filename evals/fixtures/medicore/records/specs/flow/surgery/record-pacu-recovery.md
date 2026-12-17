title: Record PACU recovery and discharge
description: The PACU nurse records Aldrete score, vitals and pain; with Aldrete 9 or more the anesthesiologist signs discharge from PACU to a ward, ICU or the ambulatory step-down area.
components: hospital-backend staff-web
initiated-by: nurse anesthesiologist
---
## Purpose

Recovery from anesthesia is watched until the patient is safe to leave PACU. Recorded by the PACU @actor:nurse; discharge signed by the @actor:anesthesiologist.

## Main flow

1. The @actor:nurse receives the patient with the anesthesia handover and records Aldrete score, vitals and pain at arrival and at intervals.
2. When Aldrete is 9 or more, the @actor:anesthesiologist signs discharge from PACU with the destination: ward, ICU, or the ambulatory step-down area.
3. The case is completed and `case-completed` is published with the procedures performed (catalogue entries) and the in-room and out-of-room times.

## Errors facing the actor

- Discharge with Aldrete below 9: "Aldrete is <score>; 9 or more is required". Nothing is signed.

## Scenarios

### Scenario: discharged to ward

- **GIVEN** a patient in PACU with Aldrete 10
- **WHEN** the @actor:anesthesiologist signs discharge to the ward
- **THEN** the case is completed

### Scenario: score too low

- **GIVEN** Aldrete 8
- **WHEN** the @actor:anesthesiologist tries to sign discharge
- **THEN** the message "Aldrete is 8; 9 or more is required" is shown
