title: Supply timeliness and warehouse availability
description: Implant use reaches consumption and billing within 1 minute (p99), the daily replenishment list is ready by 10:05, and warehouse functions are available 99.9% of the month.
components: hospital-backend
qualifies: specs/process/supplies/record-implant-use.md specs/process/supplies/supply-schedules.md specs/flow/supplies/replenish-sub-stock.md
---
## Purpose

Implants must reach the account promptly; the warehouse plans its day around the 10:00 list.

## Scenarios

### Scenario: implant use

- **GIVEN** production traffic
- **WHEN** surgery publishes `implant-used`
- **THEN** the consumption and `supply-consumed` follow within 1 minute
- **MEASURE** p99 of time from event to consumption, per day
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call

### Scenario: daily list

- **GIVEN** the 10:00 run
- **WHEN** it runs
- **THEN** every replenishment is requested by 10:05
- **MEASURE** completion time of each daily run
- **VERIFIED-IN** production — Prometheus and Grafana

### Scenario: warehouse availability

- **GIVEN** a calendar month of production traffic
- **WHEN** warehouse clerks receive, replenish, count and transfer
- **THEN** at least 99.9% of requests succeed
- **MEASURE** successful requests divided by all warehouse requests, per calendar month
- **VERIFIED-IN** production — SLO in Prometheus and Grafana
