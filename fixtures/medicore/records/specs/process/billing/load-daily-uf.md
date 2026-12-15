title: Load the daily UF value
description: Each morning at 06:00 the day's UF value is loaded from the Banco Central; if the load fails, the previous value is kept and an alert is raised.
components: hospital-backend integration
initiated-by: clock
---
## Purpose

UF amounts are converted at the UF value of the date of service, so the value must be there every day. Triggered by @actor:clock.

## Trigger

Daily at 06:00.

## Main flow

1. The day's UF value is fetched from the Banco Central through the integration engine and stored for that date.

## Edge cases

- If the load fails, the previous day's value is used for that date and an alert is raised; when a later load succeeds, the date gets its real value.

## Scenarios

### Scenario: loaded

- **GIVEN** the Banco Central reachable
- **WHEN** it is 06:00
- **THEN** today's UF value is stored

### Scenario: failure

- **GIVEN** the Banco Central unreachable
- **WHEN** the load runs
- **THEN** yesterday's value is used for today and an alert is raised
