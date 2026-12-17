title: Create a referral
description: A physician refers a patient to a specialty with priority routine, preferential or urgent; the referral is open for 180 days.
components: hospital-backend staff-web
initiated-by: physician resident-physician
---
## Purpose

A first specialist visit needs a referral (interconsulta). The @actor:physician or @actor:resident-physician creates it; booking the first visit consumes it.

## Main flow

1. The @actor:physician chooses the specialty, a priority (routine, preferential or urgent) and writes the reason for referral.
2. The referral is created as open, valid for 180 days.

## Branches

- **[1] cancelling a referral**: the referring @actor:physician cancels an open referral; it can no longer be used.

## Errors facing the actor

- No reason: "Write the reason for referral". Nothing is created.

## Scenarios

### Scenario: referral created

- **GIVEN** a patient seen in primary care
- **WHEN** the @actor:physician refers them to cardiology, preferential, with a reason
- **THEN** an open cardiology referral valid for 180 days is created

### Scenario: referral cancelled

- **GIVEN** an open referral created by this @actor:physician
- **WHEN** they cancel it
- **THEN** it is cancelled and cannot be used for booking

### Scenario: reason missing

- **GIVEN** a referral form without a reason
- **WHEN** the @actor:physician submits it
- **THEN** the message "Write the reason for referral" is shown and nothing is created
