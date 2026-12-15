title: Reserve beds for elective admissions
description: Every day at 14:00, each elective admission planned for the next day becomes a pending admission request for the bed manager to assign.
components: hospital-backend
initiated-by: clock
---
## Purpose

Elective admissions get their bed the day before, at a fixed time. Triggered by @actor:clock.

## Trigger

Daily at 14:00.

## Main flow

1. For every pre-admitted stay planned for the next day, a pending elective admission request is created on the bed board.
2. The @actor:bed-manager assigns beds to them through assign-bed.

## Edge cases

- Running twice on the same day creates no second request.
- A pre-admission cancelled before 14:00 gets no request.

## Scenarios

### Scenario: request created the day before

- **GIVEN** a pre-admission planned for Tuesday
- **WHEN** the job runs Monday at 14:00
- **THEN** a pending elective request for it appears on the bed board

### Scenario: run twice

- **GIVEN** requests already created today
- **WHEN** the job runs again
- **THEN** no second request is created
