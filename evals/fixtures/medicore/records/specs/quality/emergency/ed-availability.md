title: ED availability
description: At least 99.99% of ED requests succeed per calendar month, 24/7.
components: hospital-backend staff-web
qualifies: specs/flow/emergency/register-ed-arrival.md specs/flow/emergency/triage-patient.md specs/flow/emergency/view-ed-tracking-board.md
---
## Purpose

The ED never closes, and every minute of outage sends it to the downtime procedure.

## Scenarios

### Scenario: monthly availability

- **GIVEN** a calendar month of production traffic, 24/7
- **WHEN** ED staff register, triage, assign, dispose and view the board
- **THEN** at least 99.99% of requests succeed, about 4 minutes of failure per month at most
- **MEASURE** successful requests divided by all ED requests, per calendar month
- **VERIFIED-IN** production — SLO in Prometheus and Grafana, Alertmanager pages the on-call
