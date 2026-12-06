title: MAR worklist and alert timeliness
description: The worklist reflects an order change within 10 s, and overdue or missed notifications go out within 1 minute of the threshold, each for 99%.
components: medication-administration nurse-mobile
qualifies: specs/flow/medication-administration/view-administration-worklist.md specs/process/medication-administration/flag-overdue-and-missed-doses.md
---
## Purpose

A stale worklist leads to giving stopped drugs; a late alert to missed doses.

## Scenarios

### Scenario: worklist update

- **GIVEN** production traffic
- **WHEN** an order is changed, held or discontinued
- **THEN** the @actor:nurse worklist reflects it within 10 s
- **MEASURE** p99 of time from order change to worklist updated, per day
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call

### Scenario: dose alerts

- **GIVEN** production traffic
- **WHEN** a dose becomes overdue or missed
- **THEN** the notification goes out within 1 minute
- **MEASURE** p99 of delay after the threshold, per day
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call
