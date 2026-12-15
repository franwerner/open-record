title: Admit a patient
description: The stay is opened: by the admissions clerk for elective and transfer-in admissions, printing the barcoded wristband; by the ward nurse when an ED patient arrives on the ward.
components: hospital-backend staff-web nurse-mobile
initiated-by: receptionist nurse
---
## Purpose

Opening the stay is the formal start of hospitalisation. Who does it depends on where the patient comes from.

## Main flow

1. For an elective admission or a transfer in, the admissions @actor:receptionist opens the stay for a patient with a bed-assigned request: the stay becomes admitted (or a new linked stay is opened for a network transfer), and `stay-admitted` is published.
2. A wristband is printed with a barcode carrying the MRN and the stay id.
3. The patient is sent to the ward, where the @actor:nurse confirms arrival (confirm-arrival-on-ward).

## Branches

- **[1] an ED admission**: the ward @actor:nurse opens the stay when the patient arrives on the ward, at the same time as confirming arrival, and `stay-admitted` is published; they print a new wristband with the barcode of MRN and stay id, and remove the ED wristband. Medication administration only accepts the stay wristband.

## Errors facing the actor

- No bed assigned: "Assign a bed before admitting". Nothing is opened.
- Patient already has an open stay: the open stay is shown, as one-active-inpatient-stay requires.

## Scenarios

### Scenario: elective admission

- **GIVEN** a pre-admitted stay with a reserved bed
- **WHEN** the admissions @actor:receptionist admits the patient
- **THEN** the stay is admitted and a wristband with MRN and stay id is printed

### Scenario: ED admission opened on the ward

- **GIVEN** an ED patient with an assigned bed arriving on the ward
- **WHEN** the ward @actor:nurse opens the stay
- **THEN** the stay is admitted, arrival is confirmed, and a stay wristband with MRN and stay id is printed to replace the ED wristband

### Scenario: no bed

- **GIVEN** a pending transfer-in request without a bed
- **WHEN** the @actor:receptionist tries to admit
- **THEN** the message "Assign a bed before admitting" is shown
