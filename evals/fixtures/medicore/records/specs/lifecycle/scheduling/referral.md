title: Referral lifecycle
description: A referral is open until a first specialist visit consumes it, then attended; it expires after 180 days or can be cancelled.
components: hospital-backend
---
## Purpose

A first specialist visit needs a referral from a @actor:physician. This defines the referral's states.

## States and transitions

- new → open (create-referral)
- open → scheduled (booking a first specialist visit consumes the referral)
- scheduled → attended (the first specialist visit is completed)
- scheduled → open (the first specialist visit is cancelled or ends as no-show; the 180 days are still counted from the referral's creation)
- open → expired (180 days after the referral was created)
- open → cancelled (the referring @actor:physician cancels it)

## Scenarios

### Scenario: referral consumed by booking

- **GIVEN** an open cardiology referral
- **WHEN** a @actor:receptionist books a first cardiology visit with it
- **THEN** the referral is scheduled

### Scenario: referral attended

- **GIVEN** a scheduled referral
- **WHEN** its first specialist visit is completed
- **THEN** the referral is attended

### Scenario: referral reopened after cancellation

- **GIVEN** a referral created 100 days ago and scheduled for a first visit
- **WHEN** that visit is cancelled
- **THEN** the referral is open again and expires 80 days later

### Scenario: referral reopened after no-show

- **GIVEN** a scheduled referral
- **WHEN** its first visit is marked no-show
- **THEN** the referral is open again

### Scenario: referral expires

- **GIVEN** an open referral created 180 days ago
- **WHEN** the day ends
- **THEN** the referral is expired and can no longer be used for booking

### Scenario: expired referral cannot be used

- **GIVEN** an expired referral
- **WHEN** a @actor:receptionist tries to book a first specialist visit with it
- **THEN** the booking is refused
