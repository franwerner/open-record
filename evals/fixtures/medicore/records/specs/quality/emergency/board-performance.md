title: Tracking board freshness and load time
description: A change appears on every open board within 3 s at p95, and the board renders within 2 s with 150 active visits.
components: hospital-backend staff-web
qualifies: specs/flow/emergency/view-ed-tracking-board.md
---
## Purpose

The board is only useful if it is current and opens fast on a busy shift.

## Scenarios

### Scenario: freshness

- **GIVEN** boards open on every ED screen
- **WHEN** a visit changes (arrival, triage, assignment, disposition)
- **THEN** the change appears on every open board within 3 s
- **MEASURE** p95 of time from commit to display, over the load test run and in production
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production; production — Prometheus and Grafana

### Scenario: load time

- **GIVEN** 150 active visits at one ED
- **WHEN** a user opens the board
- **THEN** it renders within 2 s
- **MEASURE** p95 of time to fully rendered, over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production
