title: Retry telemedicine room creation
description: Telemedicine appointments with a pending room are retried every 5 minutes; with no room 1 hour before the visit, the scheduling coordinator is alerted.
components: hospital-backend integration
initiated-by: clock
---
## Purpose

A booking is never lost because @actor:telemedicine-platform was down; the room is created later, and a person is told in time if it still is not. Triggered by @actor:clock.

## Trigger

Every 5 minutes.

## Main flow

1. For every booked or confirmed telemedicine appointment marked "room pending", room creation is retried on @actor:telemedicine-platform.
2. On success, the link is stored and "room pending" is removed.
3. An appointment still without a room 1 hour before its start raises one alert to the @actor:scheduling-coordinator of its site.

## Edge cases

- The alert is raised once per appointment, not on every retry.
- Cancelled appointments are not retried.

## Scenarios

### Scenario: room created on retry

- **GIVEN** a telemedicine appointment marked room pending and the platform back online
- **WHEN** the job runs
- **THEN** the room link is stored and room pending is removed

### Scenario: alert one hour before

- **GIVEN** a telemedicine appointment starting in 59 minutes and still room pending
- **WHEN** the job runs twice
- **THEN** the @actor:scheduling-coordinator receives exactly one alert

### Scenario: cancelled not retried

- **GIVEN** a cancelled telemedicine appointment marked room pending
- **WHEN** the job runs
- **THEN** no room is requested
