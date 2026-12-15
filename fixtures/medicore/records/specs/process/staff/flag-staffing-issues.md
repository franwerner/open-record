title: Flag staffing issues
description: Credentials expiring within 60 days or due for re-verification, shifts below minimum coverage, and rotas not published 15 days before their month are flagged.
components: hospital-backend
initiated-by: clock
---
## Purpose

Staffing deadlines are tracked by the system. Triggered by @actor:clock.

## Trigger

Daily at 06:00, and immediately when an absence, swap or termination changes coverage.

## Main flow

| Item | When | Flagged to |
|---|---|---|
| Credential expiring or re-verification due | 60 days before | the @actor:credentialing-officer and the staff member |
| Published shift below minimum coverage | when it falls below | the @actor:hr-scheduler |
| Monthly rota not published | 15 days before its month | the @actor:hr-scheduler |

Each item is flagged once and clears when resolved.

## Scenarios

### Scenario: expiring ACLS

- **GIVEN** an ACLS expiring in 60 days
- **WHEN** the job runs
- **THEN** the @actor:credentialing-officer and the physician are flagged

### Scenario: coverage

- **GIVEN** a published night at minimum
- **WHEN** an absence is recorded
- **THEN** the @actor:hr-scheduler is flagged
