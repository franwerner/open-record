title: Slot lifecycle
description: A slot is open, offered to a waitlist entry, booked or blocked, and returns to open when released.
components: hospital-backend
---
## Purpose

Defines the states of a slot generated from a clinician's schedule template. While a slot is offered to a waitlist entry it cannot be booked by anyone else.

## States and transitions

- new → open (define-clinician-schedule generates the slot)
- open → booked (an appointment is booked in it)
- open → offered (offer-freed-slot-to-waitlist offers it to a waitlist entry)
- offered → booked (the waitlist offer is accepted)
- offered → open (the offer is declined or its 2-hour window expires, and no other entry matches)
- booked → open (the appointment is cancelled or rescheduled)
- open → blocked (block-schedule)
- booked → blocked (block-schedule; the appointment is listed for rebooking)
- blocked → open (the block is lifted)

## Scenarios

### Scenario: offered slot not bookable by others

- **GIVEN** a slot offered to a waitlist entry
- **WHEN** a @actor:receptionist tries to book it for another patient
- **THEN** the booking is refused

### Scenario: released slot reopens

- **GIVEN** a booked slot
- **WHEN** its appointment is cancelled
- **THEN** the slot is open

### Scenario: blocked slot not bookable

- **GIVEN** a blocked slot
- **WHEN** a @actor:receptionist tries to book it
- **THEN** the booking is refused
