title: Book an appointment
description: A receptionist books an in-person or telemedicine appointment in an open slot; first specialist visits consume an open referral.
components: hospital-backend staff-web
initiated-by: receptionist
---
## Purpose

The @actor:receptionist books outpatient appointments of every type, including first specialist visits.

## Main flow

1. The @actor:receptionist finds the patient, then chooses a specialty, a clinician or "first available", a site, and in-person or telemedicine.
2. Open slots matching the choice and the booking-window are shown.
3. The @actor:receptionist picks a slot. The system checks no-double-booking and creates the appointment as booked.
4. For telemedicine, a room is created on @actor:telemedicine-platform and its link stored on the appointment.

## Branches

- **[1] a first specialist visit**: the @actor:receptionist must choose one of the patient's open referrals for that specialty; booking consumes it.
- **[2] no acceptable slot**: the @actor:receptionist can add the patient to the waitlist.
- **[4] @actor:telemedicine-platform does not create the room**: the appointment is booked anyway and marked "room pending"; retry-telemedicine-room takes over.

## Errors facing the actor

- First specialist visit without an open referral: "An open referral to <specialty> is required". Nothing is booked.
- Patient already booked at an overlapping time: "The patient has another appointment at <time>". Nothing is booked.
- Slot taken meanwhile: "This slot is no longer available", and the slot list is refreshed.

## Scenarios

### Scenario: follow-up booked

- **GIVEN** an open dermatology slot
- **WHEN** the @actor:receptionist books a follow-up in it
- **THEN** the appointment is booked and the slot is booked

### Scenario: first specialist visit consumes referral

- **GIVEN** a patient with an open cardiology referral
- **WHEN** the @actor:receptionist books a first cardiology visit with it
- **THEN** the appointment is booked and the referral is scheduled

### Scenario: first visit without referral

- **GIVEN** a patient with no open cardiology referral
- **WHEN** the @actor:receptionist tries to book a first cardiology visit
- **THEN** the message "An open referral to cardiology is required" is shown and nothing is booked

### Scenario: telemedicine room created

- **GIVEN** an open slot in a block accepting telemedicine
- **WHEN** the @actor:receptionist books a telemedicine appointment
- **THEN** a room is created on @actor:telemedicine-platform and its link is stored on the appointment

### Scenario: slot taken meanwhile

- **GIVEN** two receptionists choosing the same slot
- **WHEN** the second confirms after the first
- **THEN** the second sees "This slot is no longer available" and the refreshed slot list
