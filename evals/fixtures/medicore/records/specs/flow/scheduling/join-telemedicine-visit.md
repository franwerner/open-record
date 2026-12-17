title: Join a telemedicine visit
description: The patient and the physician join the video room stored on the appointment; the patient joining counts as check-in.
components: hospital-backend portal staff-web integration
initiated-by: patient physician resident-physician
---
## Purpose

A telemedicine visit happens on @actor:telemedicine-platform; MediCore created the room at booking and treats the @actor:patient joining as arrival. The clinician joining is a @actor:physician or @actor:resident-physician.

## Main flow

1. The @actor:patient opens the appointment in the portal and joins the room through its stored link.
2. @actor:telemedicine-platform reports that the @actor:patient joined; the appointment is checked-in, `appointment-checked-in` is published, and it appears on the @actor:physician's worklist.
3. The @actor:physician joins from the worklist.

## Errors facing the actor

- Appointment cancelled: the join link is not shown.

## Scenarios

### Scenario: patient joins

- **GIVEN** a booked telemedicine appointment today
- **WHEN** the @actor:patient joins the room
- **THEN** the appointment is checked-in and on the @actor:physician's worklist

### Scenario: physician joins

- **GIVEN** a checked-in telemedicine appointment
- **WHEN** the @actor:physician joins from the worklist
- **THEN** both are in the same room

### Scenario: cancelled appointment

- **GIVEN** a cancelled telemedicine appointment
- **WHEN** the @actor:patient opens it in the portal
- **THEN** no join link is shown
