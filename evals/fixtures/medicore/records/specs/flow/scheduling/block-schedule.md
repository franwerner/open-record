title: Block a schedule
description: The scheduling coordinator blocks a clinician's slots for an absence; booked appointments in the period are listed for rebooking and patients are notified.
components: hospital-backend staff-web
initiated-by: scheduling-coordinator
---
## Purpose

When a clinician is absent, no one may be booked with them, and patients already booked must be told and rebooked.

## Main flow

1. The @actor:scheduling-coordinator picks a clinician, a period and a reason.
2. Every slot in the period becomes blocked.
3. Appointments in the period are listed for rebooking, and each patient is notified through @actor:messaging-gateway.

## Branches

- **[1] lifting a block**: the slots that were open before the block become open again.

## Errors facing the actor

- Period in the past: "The period has already passed". Nothing is blocked.

## Scenarios

### Scenario: absence blocks slots

- **GIVEN** a clinician with 3 booked and 9 open slots next Monday
- **WHEN** the @actor:scheduling-coordinator blocks next Monday
- **THEN** all 12 slots are blocked, the 3 appointments are listed for rebooking and the 3 patients are notified

### Scenario: block lifted

- **GIVEN** a block on next Monday with no rebooked appointments yet
- **WHEN** the block is lifted
- **THEN** the slots are open again

### Scenario: past period refused

- **GIVEN** a period that ended yesterday
- **WHEN** the @actor:scheduling-coordinator tries to block it
- **THEN** the message "The period has already passed" is shown
