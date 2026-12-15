title: Booking window
description: Staff can book up to 6 months ahead; the portal up to 90 days ahead and at least 2 hours before the appointment; portal cancellation closes 24 hours before.
components: hospital-backend portal
---
## Purpose

Limits how far ahead appointments can be booked, and how late the portal may book or cancel, so schedules stay realistic and late changes go through staff.

## Rule

| Who | Furthest ahead | Latest booking | Latest cancellation |
|---|---|---|---|
| Staff | 6 months | any time before the appointment | any time before the appointment |
| Portal (@actor:patient, @actor:caregiver) | 90 days | 2 hours before the appointment | 24 hours before the appointment |

## Scenarios

### Scenario: staff books 6 months ahead

- **GIVEN** an open slot 6 months from today
- **WHEN** a @actor:receptionist books it
- **THEN** the appointment is created

### Scenario: staff cannot book beyond 6 months

- **GIVEN** an open slot 6 months and 1 day from today
- **WHEN** a @actor:receptionist tries to book it
- **THEN** the booking is refused

### Scenario: portal cannot book beyond 90 days

- **GIVEN** an open slot 91 days from today
- **WHEN** a @actor:patient tries to book it in the portal
- **THEN** the slot is not offered

### Scenario: portal booking too late

- **GIVEN** an open slot starting in 1 hour 59 minutes
- **WHEN** a @actor:patient tries to book it in the portal
- **THEN** the slot is not offered

### Scenario: portal cancellation too late

- **GIVEN** an appointment starting in 23 hours
- **WHEN** a @actor:caregiver tries to cancel it in the portal
- **THEN** the cancellation is refused and they are told to call the clinic
