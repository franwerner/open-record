title: Check in a patient
description: A receptionist checks a patient in; copayment or FONASA/ISAPRE voucher is settled through billing first, with a payment-pending path for urgent cases.
components: scheduling billing staff-web
initiated-by: receptionist
---
## Purpose

Arrival puts the patient on the clinician's worklist. In Chile the copayment or the FONASA/ISAPRE voucher (bono) is settled at the desk, so check-in waits for billing.

## Main flow

1. The @actor:receptionist finds today's booked or confirmed appointment and confirms the patient's demographics.
2. The copayment or bono is settled through billing, and check-in waits for billing's answer.
3. Billing confirms: the appointment is checked-in, `appointment-checked-in` is published and the patient appears on the clinician's worklist.

## Branches

- **[2] urgent case**: the @actor:receptionist checks the patient in without waiting for billing; the appointment is checked-in and flagged "payment pending".
- **[2] billing does not answer within 10 seconds**: the @actor:receptionist is offered to check in with "payment pending".
- **[3] billing refuses** (for example an invalid bono): the appointment stays booked or confirmed and the reason is shown, unless the @actor:receptionist uses the urgent path.

## Errors facing the actor

- Appointment not for today: "This appointment is on <date>". Nothing changes.
- Billing refusal: billing's reason, with the option to check in as payment pending.

## Scenarios

### Scenario: checked in after payment

- **GIVEN** a confirmed appointment today
- **WHEN** the @actor:receptionist checks the patient in and billing confirms the bono
- **THEN** the appointment is checked-in and on the clinician's worklist

### Scenario: urgent with payment pending

- **GIVEN** a booked appointment today and an urgent case
- **WHEN** the @actor:receptionist checks in without waiting for billing
- **THEN** the appointment is checked-in and flagged "payment pending"

### Scenario: billing refuses

- **GIVEN** a booked appointment today
- **WHEN** billing refuses the bono
- **THEN** the appointment stays booked and billing's reason is shown

### Scenario: wrong day

- **GIVEN** an appointment tomorrow
- **WHEN** the @actor:receptionist tries to check it in
- **THEN** the message "This appointment is on <tomorrow's date>" is shown
