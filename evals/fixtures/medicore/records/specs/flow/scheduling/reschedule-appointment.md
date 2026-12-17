title: Reschedule an appointment
description: Staff, a patient or a caregiver move an appointment to another slot; the old appointment is cancelled, a new one is booked and the old slot released.
components: hospital-backend staff-web portal
initiated-by: receptionist patient caregiver
---
## Purpose

Moving an appointment must never leave the patient with none, or with two.

## Main flow

1. The @actor:receptionist, @actor:patient or @actor:caregiver opens a booked or confirmed appointment and chooses a new slot of the same type.
2. In one step, the new appointment is booked and the old one is cancelled; the old slot is released.
3. A referral consumed by the old appointment moves to the new one.

## Branches

- **[1] the @actor:patient or @actor:caregiver reschedules in the portal**: the portal booking-window and cancellation limit apply.

## Errors facing the actor

- In the portal, less than 24 hours before the appointment: "Changes within 24 hours must be made by phone". Nothing changes.
- New slot taken meanwhile: "This slot is no longer available". The old appointment stays.

## Scenarios

### Scenario: rescheduled

- **GIVEN** a booked appointment on Monday
- **WHEN** the @actor:receptionist moves it to Thursday
- **THEN** the Thursday appointment is booked, the Monday one is cancelled and the Monday slot is open

### Scenario: referral follows

- **GIVEN** a first specialist visit that consumed a referral
- **WHEN** it is rescheduled
- **THEN** the referral stays scheduled, linked to the new appointment

### Scenario: portal too late

- **GIVEN** an appointment in 20 hours
- **WHEN** the @actor:patient tries to reschedule it in the portal
- **THEN** the message "Changes within 24 hours must be made by phone" is shown and nothing changes

### Scenario: new slot taken

- **GIVEN** a chosen slot booked by someone else meanwhile
- **WHEN** the reschedule is confirmed
- **THEN** "This slot is no longer available" is shown and the original appointment stays booked
