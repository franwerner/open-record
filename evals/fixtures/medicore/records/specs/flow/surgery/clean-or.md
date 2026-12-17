title: Clean an operating room
description: The OR cleaning team accept and close room cleaning requests in nurse-mobile; the circulating nurse then marks the room ready.
components: hospital-backend nurse-mobile
initiated-by: housekeeping-staff nurse
---
## Purpose

Turnover is the OR's bottleneck. The OR cleaning team (@actor:housekeeping-staff) clean; the circulating @actor:nurse decides the room is ready.

## Main flow

1. When a patient leaves a room, a cleaning request appears for the OR cleaning team.
2. A @actor:housekeeping-staff member accepts it; the room is cleaning.
3. They close it; the room is cleaned.
4. The circulating @actor:nurse marks the room ready; it is available.

## Errors facing the actor

- Request already accepted by a colleague: "Already taken by <name>". Nothing changes.

## Scenarios

### Scenario: turnover

- **GIVEN** a patient leaving OR 2
- **WHEN** the cleaning team accepts, closes, and the @actor:nurse marks ready
- **THEN** OR 2 is available

### Scenario: already taken

- **GIVEN** a request accepted by a colleague
- **WHEN** another @actor:housekeeping-staff member accepts it
- **THEN** the message "Already taken by <colleague>" is shown
