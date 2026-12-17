title: Check-in coverage and bono latency
description: Coverage check and bono issue through I-Med complete within 3 s at p95, inside the check-in target.
components: hospital-backend integration
qualifies: specs/flow/billing/settle-at-check-in.md
---
## Purpose

The bono is the slowest step of check-in; it must fit the 3-second check-in target.

## Scenarios

### Scenario: bono issue

- **GIVEN** normal morning check-in load
- **WHEN** coverage is checked and a bono issued through the @actor:bono-provider
- **THEN** it completes within 3 s
- **MEASURE** p95 of time from request to bono issued, with an I-Med stub in the load test and against the real I-Med in production
- **VERIFIED-IN** pre-release — nightly k6 load test in staging with an I-Med stub; production — Prometheus and Grafana
