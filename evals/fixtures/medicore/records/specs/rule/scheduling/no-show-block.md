title: No-show block on portal self-booking
description: Three no-shows within 6 months block portal self-booking for 90 days; a receptionist can lift the block with a reason.
components: hospital-backend portal
---
## Purpose

Repeated no-shows waste slots other patients need. Blocking self-booking moves those patients to staff-assisted booking without denying care.

## Rule

- When a patient reaches 3 no-shows within any 6-month period, portal self-booking is blocked for 90 days from the third no-show.
- While blocked, the patient can still be booked by staff.
- A @actor:receptionist can lift the block early, with a mandatory reason.

## Scenarios

### Scenario: third no-show blocks

- **GIVEN** a patient with 2 no-shows in the last 6 months
- **WHEN** a third appointment becomes no-show
- **THEN** portal self-booking is blocked for 90 days

### Scenario: no-shows spread over more than 6 months

- **GIVEN** a patient with no-shows 7 months ago, 4 months ago and today
- **WHEN** today's no-show is recorded
- **THEN** self-booking is not blocked

### Scenario: staff can still book

- **GIVEN** a patient blocked from self-booking
- **WHEN** a @actor:receptionist books an appointment for them
- **THEN** the appointment is created

### Scenario: block ends after 90 days

- **GIVEN** a block that started 90 days ago
- **WHEN** the @actor:patient opens the portal booking
- **THEN** self-booking is available again

### Scenario: block lifted with reason

- **GIVEN** a blocked patient
- **WHEN** a @actor:receptionist lifts the block without a reason
- **THEN** the block stays and a reason is requested
