title: Ward alert timeliness
description: NEWS2 physician alerts arrive within 30 s, rapid-response alerts within 10 s, and cleaning requests within 30 s, each for 99% of cases.
components: hospital-backend nurse-mobile
qualifies: specs/rule/inpatient/news2-escalation.md specs/process/inpatient/request-bed-cleaning.md
---
## Purpose

An escalation is only as good as its delivery time.

## Scenarios

### Scenario: physician alert

- **GIVEN** production traffic
- **WHEN** vitals giving NEWS2 5 are saved
- **THEN** the responsible @actor:physician receives the alert on their phone within 30 s
- **MEASURE** p99 of time from vitals saved to push delivered, per day
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call

### Scenario: rapid-response alert

- **GIVEN** production traffic
- **WHEN** vitals giving NEWS2 7 are saved
- **THEN** the @actor:rapid-response-team phone receives the alert within 10 s
- **MEASURE** p99 of time from vitals saved to push delivered, per day
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call

### Scenario: cleaning request

- **GIVEN** production traffic
- **WHEN** a bed becomes dirty
- **THEN** the cleaning request appears in the @actor:housekeeping-staff app within 30 s
- **MEASURE** p99 of time from bed dirty to request shown, per day
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call
