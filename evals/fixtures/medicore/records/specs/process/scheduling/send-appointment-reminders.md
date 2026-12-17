title: Send appointment reminders
description: Reminders are sent 48 hours and 2 hours before each appointment by SMS or WhatsApp, email only without a mobile, with confirm and cancel options.
components: hospital-backend integration
initiated-by: clock
---
## Purpose

Reminders reduce no-shows and let patients free slots they will not use. Triggered by @actor:clock.

## Trigger

Every appointment that is booked or confirmed reaches 48 hours, and again 2 hours, before its start.

## Main flow

1. A reminder is sent through @actor:messaging-gateway, by SMS or WhatsApp to the patient's mobile, with the date, time, site or telemedicine link, and confirm and cancel options.
2. Without a mobile number, the reminder is sent by email.
3. The delivery receipt returned by @actor:messaging-gateway is stored on the appointment.

## Edge cases

- An appointment booked less than 48 hours ahead gets only the 2-hour reminder.
- Cancelled appointments and deceased patients get no reminder.
- Each reminder is sent at most once, even if the job runs twice.

## Scenarios

### Scenario: 48-hour reminder

- **GIVEN** a booked appointment in 48 hours and a patient with a mobile
- **WHEN** the reminder time is reached
- **THEN** one SMS or WhatsApp reminder with confirm and cancel options is sent

### Scenario: email fallback

- **GIVEN** a patient with no mobile and an email
- **WHEN** the reminder time is reached
- **THEN** the reminder is sent by email

### Scenario: late booking

- **GIVEN** an appointment booked 20 hours before its start
- **WHEN** reminders run
- **THEN** only the 2-hour reminder is sent

### Scenario: cancelled appointment

- **GIVEN** a cancelled appointment
- **WHEN** its reminder time is reached
- **THEN** no reminder is sent

### Scenario: run twice

- **GIVEN** a reminder already sent
- **WHEN** the job runs again
- **THEN** no second reminder is sent
