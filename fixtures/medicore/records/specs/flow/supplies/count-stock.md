title: Count stock
description: The warehouse clerk counts a location and adjusts differences with a reason; large adjustments wait for the warehouse supervisor.
components: hospital-backend staff-web
initiated-by: warehouse-clerk
---
## Purpose

Counts keep recorded stock honest. Done by the @actor:warehouse-clerk on the schedule: OR and ICU weekly, other sub-stocks monthly, central warehouse quarterly.

## Main flow

1. The @actor:warehouse-clerk counts each item and lot at the location.
2. Differences are adjusted with a reason; those over the approval threshold wait for the warehouse supervisor.
3. The count is recorded as done for the schedule.

## Scenarios

### Scenario: count

- **GIVEN** the ICU weekly count due
- **WHEN** the @actor:warehouse-clerk counts and adjusts small differences
- **THEN** the count is done and stock matches

### Scenario: approval

- **GIVEN** a difference over CLP 200,000
- **WHEN** it is adjusted
- **THEN** it waits for the warehouse supervisor
