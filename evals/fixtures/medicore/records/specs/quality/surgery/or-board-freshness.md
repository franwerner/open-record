title: OR board and family screen freshness
description: A change appears on the OR board within 3 s at p95, and a stage change on the family screen within 10 s at p99.
components: hospital-backend staff-web
qualifies: specs/flow/surgery/view-or-board.md specs/rule/surgery/family-waiting-screen.md
---
## Purpose

The OR runs on its board; families wait on their screen.

## Scenarios

### Scenario: OR board

- **GIVEN** OR boards open
- **WHEN** a case changes stage
- **THEN** every open board shows it within 3 s
- **MEASURE** p95 of time from commit to display, over the load test run and in production
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production; production — Prometheus and Grafana

### Scenario: family screen

- **GIVEN** production traffic
- **WHEN** a case changes stage
- **THEN** the family screen shows it within 10 s
- **MEASURE** p99 of time from commit to display, per day
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call
