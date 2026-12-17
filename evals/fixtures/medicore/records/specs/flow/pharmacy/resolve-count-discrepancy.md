title: Resolve a controlled drug count discrepancy
description: The head of pharmacy closes a controlled-drug count discrepancy with a reason, unblocking the next count.
components: hospital-backend staff-web
initiated-by: pharmacist
---
## Purpose

A controlled-drug discrepancy is investigated and closed by the head of pharmacy (a @actor:pharmacist role) before counting continues.

## Main flow

1. The head of pharmacy opens the discrepancy, with the counts and movements since the last closed count.
2. They close it with a reason; recorded stock is set to the counted quantity and the libro de control records the correction.

## Errors facing the actor

- No reason: "Give a reason". It stays open.
- Not the head of pharmacy: the close action is not offered.

## Scenarios

### Scenario: closed

- **GIVEN** an open discrepancy of one ampoule
- **WHEN** the head of pharmacy closes it with a reason
- **THEN** recorded stock is corrected and the next count can be signed

### Scenario: other pharmacist

- **GIVEN** an open discrepancy
- **WHEN** a @actor:pharmacist who is not head of pharmacy opens it
- **THEN** no close action is offered
