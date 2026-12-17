title: Who-is-on-duty lookup performance
description: On-duty lookups answer within 200 ms at p95, reflect changes within 1 minute, and are available 99.99% of the month.
components: hospital-backend
qualifies: specs/rule/staff/on-duty-resolution.md specs/flow/staff/view-who-is-on-duty.md
---
## Purpose

Every routed clinical alert asks staff who is on duty; it must be fast, current and always there.

## Scenarios

### Scenario: lookup latency

- **GIVEN** alert routing load across the network
- **WHEN** a module asks who is on duty for a role
- **THEN** it is answered within 200 ms
- **MEASURE** p95 of response time over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production

### Scenario: propagation

- **GIVEN** production traffic
- **WHEN** a shift boundary passes or a swap or absence takes effect
- **THEN** lookups and boards reflect it within 1 minute
- **MEASURE** p99 of time from change to reflected, per day
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call

### Scenario: availability

- **GIVEN** a calendar month of production traffic, 24/7
- **WHEN** modules ask who is on duty
- **THEN** at least 99.99% of lookups succeed
- **MEASURE** successful lookups divided by all lookups, per calendar month
- **VERIFIED-IN** production — SLO in Prometheus and Grafana, Alertmanager pages the on-call
