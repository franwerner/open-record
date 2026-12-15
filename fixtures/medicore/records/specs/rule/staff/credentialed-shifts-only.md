title: Credentialed shifts only
description: A clinical shift can only be assigned to someone with valid credentials for that unit's profession and specialty, and service membership there.
components: hospital-backend
---
## Purpose

A rota must never put someone on a shift they are not entitled to work.

## Rule

- A clinical shift can only be assigned to a staff member who holds every credential required-credentials lists for that unit's profession and specialty, valid for the whole shift, and who is a member of that unit's service.
- When a credential lapses, the staff member's future shifts that need it are flagged to the @actor:hr-scheduler.

## Scenarios

### Scenario: lapsed ACLS

- **GIVEN** an ICU physician whose ACLS expires on the 10th
- **WHEN** the @actor:hr-scheduler assigns them an ICU shift on the 12th
- **THEN** the assignment is refused

### Scenario: not a member

- **GIVEN** a nurse who is not a member of ward 4A
- **WHEN** they are assigned a 4A shift
- **THEN** the assignment is refused

### Scenario: lapse flags future shifts

- **GIVEN** a physician with ED shifts next week whose ACLS expires today
- **WHEN** the credential lapses
- **THEN** next week's ED shifts are flagged to the @actor:hr-scheduler
