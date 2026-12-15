title: Self-book an appointment in the portal
description: A patient or caregiver books primary care, a follow-up or lab sample collection in the portal, within the booking window and unless blocked for no-shows.
components: hospital-backend portal
initiated-by: patient caregiver
---
## Purpose

The @actor:patient, or a @actor:caregiver acting for them, books the appointment types portal-booking-scope allows without calling the clinic.

## Main flow

1. The @actor:patient or @actor:caregiver chooses an appointment type the portal allows.
2. Open slots matching it and the portal booking-window are shown.
3. They pick a slot; the system checks no-double-booking and creates the appointment as booked.
4. For telemedicine, a room is created on @actor:telemedicine-platform and its link is shown.

## Branches

- **[1] the patient is blocked for no-shows**: no booking is offered; they are told to call the clinic and until when the block lasts.
- **[4] @actor:telemedicine-platform does not create the room**: the appointment is booked anyway and marked "room pending"; the link is shown once retry-telemedicine-room has created it.

## Errors facing the actor

- No slots: "No appointments available in the next 90 days. Please call the clinic."
- Slot taken meanwhile: "This appointment was just taken", and the slot list is refreshed.

## Scenarios

### Scenario: primary care self-booked

- **GIVEN** an open primary care slot in 3 days
- **WHEN** the @actor:patient books it
- **THEN** the appointment is booked

### Scenario: caregiver books for child

- **GIVEN** a @actor:caregiver authorised to act for a child
- **WHEN** they book lab sample collection for the child
- **THEN** the appointment is booked on the child's record

### Scenario: blocked patient

- **GIVEN** a @actor:patient blocked for no-shows until 1 March
- **WHEN** they open booking in the portal
- **THEN** no booking is offered and they are told to call the clinic, blocked until 1 March

### Scenario: no slots

- **GIVEN** no open primary care slots in the next 90 days
- **WHEN** the @actor:patient searches
- **THEN** the message "No appointments available in the next 90 days. Please call the clinic." is shown
