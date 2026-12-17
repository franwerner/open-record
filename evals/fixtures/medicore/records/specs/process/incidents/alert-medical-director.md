title: Alert the medical director
description: When an incident is suggested or set as severe or death, the hospital's medical director receives a clinical alert (push and in-app) within 1 hour.
components: hospital-backend nurse-mobile
initiated-by: clock
---
## Purpose

Someone may need to act now on a severe incident. Recorded as initiated by @actor:clock; the actual trigger is the internal event below.

## Trigger

An incident reported with suggested severity severe or death, or its severity set to one of them.

## Main flow

1. The medical director (a role) of the hospital receives a clinical alert, push and in-app, with incident type, unit and severity, within 1 hour.

## Edge cases

- One alert per incident, even if the severity is set again.

## Scenarios

### Scenario: alerted

- **GIVEN** a report suggested as death
- **WHEN** it is submitted
- **THEN** the medical director is alerted within 1 hour

### Scenario: once

- **GIVEN** an incident already alerted
- **WHEN** the @actor:patient-safety-officer confirms severity severe
- **THEN** no second alert is sent
