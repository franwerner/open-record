title: National registry change freshness
description: Pushed deaths and name changes are applied within 1 minute for 99% of pushes; the nightly sync finishes by 06:00.
components: hospital-backend integration
qualifies: specs/process/patient-registry/receive-registry-notifications.md specs/process/patient-registry/nightly-registry-sync.md
---
## Purpose

A death not yet applied lets reminders and appointments continue for someone who has died; the nightly safety net must be done before outpatient clinics open.

## Scenarios

### Scenario: push applied

- **GIVEN** a death or name change pushed by @actor:national-health-id
- **WHEN** it reaches the integration engine
- **THEN** it is applied to the record within 1 minute
- **MEASURE** p99 of time from receipt to applied, per day
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call

### Scenario: nightly sync done before clinics open

- **GIVEN** the nightly sync starting at 02:00
- **WHEN** it runs
- **THEN** it finishes by 06:00
- **MEASURE** completion time of each nightly run
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call
