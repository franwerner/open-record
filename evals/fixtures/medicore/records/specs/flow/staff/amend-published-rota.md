title: Amend a published rota
description: The hr-scheduler changes a published rota with a reason, under the same checks; the people affected are notified.
components: hospital-backend staff-web
initiated-by: hr-scheduler
---
## Purpose

Plans change after publication; changes must be explained and announced. Done by the @actor:hr-scheduler.

## Main flow

1. The @actor:hr-scheduler changes assignments on a published rota, with a reason; the same checks as build-rota apply.
2. The rota is amended; each person affected is notified.

## Scenarios

### Scenario: amended

- **GIVEN** a published rota
- **WHEN** the @actor:hr-scheduler moves a nurse from the 12th to the 13th with a reason
- **THEN** it is amended and the nurse is notified

### Scenario: same checks

- **GIVEN** a published rota
- **WHEN** an amendment would break minimum rest
- **THEN** it is refused
