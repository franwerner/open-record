title: Publish a rota
description: The hr-scheduler publishes a unit's monthly rota at least 15 days before the month; staff are notified by email and inbox.
components: hospital-backend staff-web
initiated-by: hr-scheduler
---
## Purpose

Staff plan their lives around the rota; it is published well before the month. Done by the @actor:hr-scheduler.

## Main flow

1. The @actor:hr-scheduler publishes a draft rota.
2. It becomes the published rota; each staff member on it receives an email (non-clinical channel) and an inbox notice.

## Edge cases

- A rota not published 15 days before its month starts is flagged to the @actor:hr-scheduler.

## Errors facing the actor

- Shifts below minimum coverage without a reason: those shifts are named; publishing is refused.

## Scenarios

### Scenario: published

- **GIVEN** a complete draft for March on 10 February
- **WHEN** the @actor:hr-scheduler publishes it
- **THEN** it is published and everyone on it is emailed

### Scenario: late

- **GIVEN** the March draft unpublished on 14 February
- **WHEN** the date passes
- **THEN** it is flagged to the @actor:hr-scheduler
