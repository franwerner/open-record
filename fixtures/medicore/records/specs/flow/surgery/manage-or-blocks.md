title: Manage OR blocks
description: The OR scheduler sets weekly OR time blocks per service or surgeon and room; a service can release its block early.
components: hospital-backend staff-web
initiated-by: or-scheduler
---
## Purpose

Services own regular OR time. The @actor:or-scheduler maintains it.

## Main flow

1. The @actor:or-scheduler defines weekly blocks: room, day, start and end, owning service or @actor:surgeon.
2. Blocks appear on the OR schedule; only the owner can book into them until they are released.

## Branches

- **[2] the owning service releases a block early**: the @actor:or-scheduler records the release and the time goes to the general pool.

## Errors facing the actor

- Overlapping blocks in a room: "Overlaps with <block>". Nothing is saved.

## Scenarios

### Scenario: block defined

- **GIVEN** OR 3 free on Tuesdays
- **WHEN** the @actor:or-scheduler assigns Tuesdays 08:00-14:00 to orthopedics
- **THEN** only orthopedics can book there until release

### Scenario: early release

- **GIVEN** orthopedics will not use next Tuesday
- **WHEN** the release is recorded
- **THEN** next Tuesday's block is in the general pool
