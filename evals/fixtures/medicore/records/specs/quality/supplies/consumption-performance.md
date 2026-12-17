title: Point-of-use consumption performance
description: Scanning a supply to consumption takes at most 1 s at p95, and bedside and OR consumption is available 99.95% of the month.
components: hospital-backend nurse-mobile
qualifies: specs/flow/supplies/record-supply-consumption.md
---
## Purpose

Point-of-use scanning only works if it is quick and always there.

## Scenarios

### Scenario: scan latency

- **GIVEN** normal ward and OR load
- **WHEN** a @actor:nurse scans a chargeable item against a patient
- **THEN** consumption is recorded within 1 s
- **MEASURE** p95 of server response time over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production

### Scenario: availability

- **GIVEN** a calendar month of production traffic, 24/7
- **WHEN** nurses record consumption at the bedside and in the OR
- **THEN** at least 99.95% of requests succeed
- **MEASURE** successful requests divided by all consumption requests, per calendar month
- **VERIFIED-IN** production — SLO in Prometheus and Grafana, Alertmanager pages the on-call
