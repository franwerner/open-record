title: Request bed cleaning
description: When a bed becomes dirty, a cleaning request is sent to housekeeping's phone app; a bed still dirty after 60 minutes is flagged on the bed board.
components: hospital-backend
initiated-by: clock
---
## Purpose

Bed turnover is the bottleneck of admissions. Cleaning is requested the moment a bed is vacated. Recorded as initiated by @actor:clock: the request follows the internal event below, and the 60-minute flag is timed.

## Trigger

A bed becomes dirty (discharge, transfer, or a death once the body has been removed); and every minute for the 60-minute check.

## Main flow

1. A cleaning request for the bed is sent to the @actor:housekeeping-staff phone app of that ward.
2. A bed still dirty 60 minutes after it became dirty is flagged on the bed board.

## Edge cases

- The same bed-vacated event delivered twice creates one request.

## Scenarios

### Scenario: request sent

- **GIVEN** a patient discharged from 3B-12
- **WHEN** the bed becomes dirty
- **THEN** a cleaning request for 3B-12 appears in the housekeeping app

### Scenario: flagged after 60 minutes

- **GIVEN** a bed dirty for 60 minutes with its request not accepted
- **WHEN** the time passes
- **THEN** the bed is flagged on the bed board
