title: Clean a bed
description: Housekeeping staff accept a cleaning request in their phone app and close it when the bed is clean; the bed becomes available.
components: hospital-backend
initiated-by: housekeeping-staff
---
## Purpose

A vacated bed is not usable until it is clean. @actor:housekeeping-staff work from cleaning requests on a phone app.

## Main flow

1. The @actor:housekeeping-staff member accepts a cleaning request; the bed becomes cleaning.
2. When done, they close the request; the bed becomes available on the bed board.

## Errors facing the actor

- Request already accepted by someone else: "Already taken by <name>". Nothing changes.

## Scenarios

### Scenario: bed cleaned

- **GIVEN** a dirty bed with an open cleaning request
- **WHEN** a @actor:housekeeping-staff member accepts it and later closes it
- **THEN** the bed is cleaning, then available

### Scenario: already taken

- **GIVEN** a cleaning request accepted by a colleague
- **WHEN** another @actor:housekeeping-staff member tries to accept it
- **THEN** the message "Already taken by <colleague>" is shown
