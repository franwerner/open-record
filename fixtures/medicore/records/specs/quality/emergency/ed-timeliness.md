title: ED flag and pre-arrival timeliness
description: Re-triage, long-wait and observation flags appear within 1 minute of falling due, and a network pre-arrival appears at the receiving hospital within 1 minute, each for 99% of cases.
components: hospital-backend
qualifies: specs/process/emergency/flag-overdue-retriage.md specs/process/emergency/flag-long-waits.md specs/process/emergency/flag-long-observation.md specs/flow/emergency/transfer-to-another-hospital.md
---
## Purpose

A late flag defeats its purpose; a late pre-arrival leaves the receiving ED unprepared.

## Scenarios

### Scenario: flags on time

- **GIVEN** production traffic
- **WHEN** a re-triage, long-wait or observation flag falls due
- **THEN** it appears on the board within 1 minute
- **MEASURE** p99 of time from due to shown, per day
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call

### Scenario: network pre-arrival

- **GIVEN** production traffic
- **WHEN** a transfer to a network hospital is recorded
- **THEN** the pre-arrival appears on the receiving hospital's board within 1 minute
- **MEASURE** p99 of time from transfer recorded to pre-arrival shown, per day
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call
