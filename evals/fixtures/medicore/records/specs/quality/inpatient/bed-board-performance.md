title: Bed board freshness and load time
description: A change appears on every open bed board within 3 s at p95, and the board renders within 2 s for a 400-bed hospital.
components: hospital-backend staff-web
qualifies: specs/flow/inpatient/view-bed-board.md
---
## Purpose

The @actor:bed-manager decides on what the board shows; it must be current and quick.

## Scenarios

### Scenario: freshness

- **GIVEN** bed boards open across a hospital
- **WHEN** a bed changes state
- **THEN** the change appears on every open board within 3 s
- **MEASURE** p95 of time from commit to display, over the load test run and in production
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production; production — Prometheus and Grafana

### Scenario: load time

- **GIVEN** a 400-bed hospital
- **WHEN** a user opens its bed board
- **THEN** it renders within 2 s
- **MEASURE** p95 of time to fully rendered, over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production
