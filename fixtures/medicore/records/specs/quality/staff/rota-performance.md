title: Rota management performance
description: A rota assignment with all checks completes within 500 ms at p95; rota management is available 99.9% of the month.
components: hospital-backend staff-web
qualifies: specs/flow/staff/build-rota.md
---
## Purpose

Building a month of rotas means thousands of checked assignments.

## Scenarios

### Scenario: assignment

- **GIVEN** a unit rota being built
- **WHEN** the @actor:hr-scheduler assigns a shift
- **THEN** the checks and save complete within 500 ms
- **MEASURE** p95 of server response time over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production

### Scenario: availability

- **GIVEN** a calendar month of production traffic
- **WHEN** hr-schedulers build and amend rotas
- **THEN** at least 99.9% of requests succeed
- **MEASURE** successful requests divided by all rota requests, per calendar month
- **VERIFIED-IN** production — SLO in Prometheus and Grafana
