title: Release unused OR blocks
description: 72 hours before a block, its unbooked time is released to the OR scheduler's general pool, bookable by any service.
components: hospital-backend
initiated-by: clock
---
## Purpose

Owned OR time that will not be used goes to others in time to plan. Triggered by @actor:clock.

## Trigger

Every hour.

## Main flow

1. For each block starting in 72 hours or less, its unbooked time is released to the general pool.
2. Any service can book released time through the @actor:or-scheduler.

## Scenarios

### Scenario: released

- **GIVEN** an orthopedics block in 72 hours with 3 of 6 hours unbooked
- **WHEN** the job runs
- **THEN** the 3 unbooked hours are in the general pool

### Scenario: fully booked

- **GIVEN** a fully booked block
- **WHEN** the job runs
- **THEN** nothing is released
