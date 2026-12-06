title: Deactivate a staff member urgently
description: For an urgent termination, the system administrator deactivates the staff member at once, without waiting for the nightly ERP file.
components: staff access-control staff-web
initiated-by: system-administrator
---
## Purpose

Some terminations cannot wait until tonight. The @actor:system-administrator acts at once.

## Main flow

1. The @actor:system-administrator deactivates the staff member, with a reason.
2. They become inactive, their access is revoked immediately, and their future shifts are flagged.

## Branches

- **[1] the termination later arrives from the ERP**: it is matched, not duplicated.

## Errors facing the actor

- No reason: "Give a reason". Nothing changes.

## Scenarios

### Scenario: deactivated

- **GIVEN** an active staff member dismissed this morning
- **WHEN** the @actor:system-administrator deactivates them
- **THEN** they cannot sign in and their future shifts are flagged
