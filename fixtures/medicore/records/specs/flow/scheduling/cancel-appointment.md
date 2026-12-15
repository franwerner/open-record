title: Cancel an appointment
description: Staff, a patient or a caregiver cancel an appointment; the slot is released and offered to the waitlist.
components: hospital-backend staff-web portal
initiated-by: receptionist patient caregiver
---
## Purpose

A cancelled appointment frees a slot someone else needs.

## Main flow

1. The @actor:receptionist, @actor:patient or @actor:caregiver cancels a booked or confirmed appointment, with a reason chosen from a list.
2. The appointment is cancelled and its slot released, which triggers offer-freed-slot-to-waitlist.

## Branches

- **[1] in the portal, less than 24 hours before**: the cancellation is refused and they are told to call the clinic.

## Errors facing the actor

- In the portal within 24 hours: "Cancellations within 24 hours must be made by phone". Nothing changes.
- Appointment already checked in, completed, cancelled or no-show: the cancel action is not offered.

## Scenarios

### Scenario: cancelled and slot released

- **GIVEN** a booked appointment in 3 days
- **WHEN** the @actor:patient cancels it in the portal
- **THEN** the appointment is cancelled and the slot is released to the waitlist

### Scenario: portal within 24 hours

- **GIVEN** an appointment in 10 hours
- **WHEN** the @actor:caregiver tries to cancel it in the portal
- **THEN** the message "Cancellations within 24 hours must be made by phone" is shown and the appointment stays booked

### Scenario: staff cancel late

- **GIVEN** an appointment in 1 hour
- **WHEN** the @actor:receptionist cancels it
- **THEN** it is cancelled
