title: Receive reminder replies
description: Confirm and cancel replies from the messaging gateway confirm or cancel the appointment, exactly once.
components: hospital-backend integration
initiated-by: messaging-gateway
---
## Purpose

Patients answer reminders by SMS or WhatsApp. @actor:messaging-gateway passes their replies on, and the appointment follows.

## Trigger

A reply to a reminder, forwarded by @actor:messaging-gateway.

## Main flow

1. The reply is matched to its reminder and appointment.
2. Confirm: a booked appointment becomes confirmed.
3. Cancel: the appointment is cancelled and its slot released, as cancel-appointment does.

## Edge cases

- A cancel reply less than 24 hours before the appointment is not applied; the patient is answered that changes within 24 hours are made by phone.
- A reply for an appointment no longer booked or confirmed is ignored, and the patient is answered with its current status.
- A reply that is neither confirm nor cancel is ignored.
- The same reply delivered twice is applied once.

## Scenarios

### Scenario: confirm reply

- **GIVEN** a booked appointment in 48 hours
- **WHEN** the patient replies confirm
- **THEN** the appointment is confirmed

### Scenario: cancel reply

- **GIVEN** a booked appointment in 48 hours
- **WHEN** the patient replies cancel
- **THEN** the appointment is cancelled and its slot released

### Scenario: cancel too late

- **GIVEN** an appointment in 2 hours
- **WHEN** the patient replies cancel
- **THEN** the appointment stays booked and the patient is told to call the clinic

### Scenario: duplicate reply

- **GIVEN** a confirm reply already applied
- **WHEN** it is delivered again
- **THEN** nothing changes
