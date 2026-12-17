title: Mark no-shows
description: An appointment with no check-in 30 minutes after its start becomes no-show; the third no-show in 6 months blocks portal self-booking.
components: hospital-backend
initiated-by: clock
---
## Purpose

Records who did not come, frees the clinician's worklist, and applies the no-show-block rule. Triggered by @actor:clock.

## Trigger

A booked or confirmed appointment reaches 30 minutes after its start without check-in.

## Main flow

1. The appointment becomes no-show.
2. The patient's no-shows in the last 6 months are counted; if this is the third, portal self-booking is blocked for 90 days.

## Edge cases

- A no-show the clinician overrides no longer counts towards the block.
- Running twice for the same appointment marks it once.

## Scenarios

### Scenario: marked no-show

- **GIVEN** a booked appointment that started 30 minutes ago with no check-in
- **WHEN** the job runs
- **THEN** the appointment is no-show

### Scenario: third no-show blocks

- **GIVEN** a patient with 2 no-shows in the last 6 months
- **WHEN** a third appointment is marked no-show
- **THEN** portal self-booking is blocked for 90 days

### Scenario: overridden no-show not counted

- **GIVEN** a patient with 2 no-shows in 6 months, one of them overridden by the clinician
- **WHEN** another appointment is marked no-show
- **THEN** self-booking is not blocked
