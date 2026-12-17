title: Incident automation timeliness
description: Automatic incidents open within 1 minute of their trigger, and the medical director alert is delivered within 1 minute of the severity being set, each for 99%.
components: hospital-backend nurse-mobile
qualifies: specs/process/incidents/open-automatic-incidents.md specs/process/incidents/alert-medical-director.md
---
## Purpose

The rule allows 1 hour for the medical director alert; the system should take far less.

## Scenarios

### Scenario: automatic incident

- **GIVEN** production traffic
- **WHEN** `count-exception-signed` or `wrong-patient-dose-recorded` is published
- **THEN** the incident is open within 1 minute
- **MEASURE** p99 of time from event to incident, per day
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call

### Scenario: medical director alert

- **GIVEN** production traffic
- **WHEN** an incident is set or suggested as severe or death
- **THEN** the alert is delivered within 1 minute
- **MEASURE** p99 of time from severity to push delivered, per day
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call
