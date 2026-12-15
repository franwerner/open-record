title: No double booking
description: A slot holds one appointment unless overbooked, a patient never holds two overlapping appointments, and a clinician is never scheduled at two sites at once.
components: hospital-backend
---
## Purpose

Double bookings waste clinician time and send patients to appointments that cannot happen.

## Rule

- A slot holds at most one appointment. The only exception is an overbooked appointment (sobrecupo), which does not occupy a slot.
- A patient cannot hold two appointments whose times overlap, at any site.
- A clinician cannot have schedule blocks at two sites whose times overlap.

## Scenarios

### Scenario: booked slot refused

- **GIVEN** a slot that already holds an appointment
- **WHEN** a @actor:receptionist tries to book another appointment in it
- **THEN** the booking is refused and the slot keeps its one appointment

### Scenario: overlapping patient appointments refused

- **GIVEN** a patient with an appointment from 10:00 to 10:20 at one clinic
- **WHEN** an appointment from 10:15 to 10:35 at another clinic is booked for them
- **THEN** the booking is refused

### Scenario: clinician at two sites refused

- **GIVEN** a clinician scheduled at Hospital A on Mondays 08:00-12:00
- **WHEN** the @actor:scheduling-coordinator adds a block for them at Clinic B on Mondays 11:00-13:00
- **THEN** the block is refused

### Scenario: overbooking does not use a slot

- **GIVEN** a session with every slot booked
- **WHEN** the clinician authorises a sobrecupo
- **THEN** the extra appointment is created without occupying any slot
