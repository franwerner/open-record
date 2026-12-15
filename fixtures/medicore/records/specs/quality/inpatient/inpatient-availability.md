title: Inpatient availability
description: At least 99.99% of inpatient requests succeed per calendar month, 24/7.
components: hospital-backend nurse-mobile staff-web
qualifies: specs/flow/inpatient/record-vital-signs.md specs/flow/inpatient/view-bed-board.md specs/flow/inpatient/assign-bed.md
---
## Purpose

Wards run 24/7; an outage sends every ward to the downtime procedure.

## Scenarios

### Scenario: monthly availability

- **GIVEN** a calendar month of production traffic, 24/7
- **WHEN** ward staff and the @actor:bed-manager use inpatient functions
- **THEN** at least 99.99% of requests succeed
- **MEASURE** successful requests divided by all inpatient requests, per calendar month
- **VERIFIED-IN** production — SLO in Prometheus and Grafana, Alertmanager pages the on-call
