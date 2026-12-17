title: Build an on-call rota
description: The hr-scheduler builds per-service on-call rotas, on-site or de llamado (answer within 10 minutes, on site within 60), under the same checks.
components: hospital-backend staff-web
initiated-by: hr-scheduler
---
## Purpose

Services such as anesthesia and surgery need someone reachable around the clock. Built by the @actor:hr-scheduler.

## Main flow

1. The @actor:hr-scheduler assigns, per service and period, the on-call person and whether on-site or de llamado.
2. The same credential and labour checks run as for shifts.
3. It is published with the monthly rota.

## Scenarios

### Scenario: de llamado

- **GIVEN** general surgery at Hospital A
- **WHEN** a surgeon is assigned de llamado for Saturday night
- **THEN** they are the on-call surgeon, expected to answer within 10 minutes and be on site within 60

### Scenario: credential check

- **GIVEN** an anesthesiologist whose ACLS lapses on the 3rd
- **WHEN** they are put on call on the 4th
- **THEN** it is refused
