title: Appointment lifecycle
description: An appointment moves from booked through confirmed, checked-in and in-progress to completed, or ends cancelled or no-show.
components: hospital-backend
---
## Purpose

Defines the states of an outpatient appointment, in person or telemedicine, and the only ways it moves between them. Rescheduling cancels the old appointment and creates a new one. "Payment pending" is a flag on a checked-in appointment, not a state.

## States and transitions

- new → booked (book-appointment, self-book-appointment, overbook-appointment, a waitlist offer accepted, or reschedule-appointment creating the new appointment)
- booked → confirmed (the @actor:patient or @actor:caregiver confirms by reminder reply or in the portal)
- booked → checked-in (check-in-patient, or joining the telemedicine visit)
- confirmed → checked-in (check-in-patient, or joining the telemedicine visit)
- checked-in → in-progress (ehr publishes encounter-started for the visit)
- in-progress → completed (ehr publishes encounter-closed for the visit)
- booked → cancelled (cancel-appointment, reschedule-appointment, a cancel reply, or the patient's death)
- confirmed → cancelled (cancel-appointment, reschedule-appointment, a cancel reply, or the patient's death)
- booked → no-show (mark-no-shows, 30 minutes after the start with no check-in)
- confirmed → no-show (mark-no-shows, 30 minutes after the start with no check-in)
- no-show → checked-in (the clinician overrides the no-show)

## Scenarios

### Scenario: confirmed by reply

- **GIVEN** a booked appointment
- **WHEN** the @actor:patient replies "confirm" to the reminder
- **THEN** the appointment is confirmed

### Scenario: checked in without confirming

- **GIVEN** a booked appointment never confirmed
- **WHEN** the @actor:receptionist checks the patient in
- **THEN** the appointment is checked-in

### Scenario: completed on encounter close

- **GIVEN** an in-progress appointment
- **WHEN** ehr publishes encounter-closed for its visit
- **THEN** the appointment is completed

### Scenario: no-show overridden

- **GIVEN** an appointment marked no-show
- **WHEN** the clinician overrides it because the patient did come
- **THEN** the appointment is checked-in

### Scenario: completed appointment cannot be cancelled

- **GIVEN** a completed appointment
- **WHEN** anyone tries to cancel it
- **THEN** it stays completed

### Scenario: cancelled appointment cannot be checked in

- **GIVEN** a cancelled appointment
- **WHEN** the @actor:receptionist tries to check it in
- **THEN** it stays cancelled
