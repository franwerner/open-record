title: STAT turnaround
description: STAT lab results are released within 60 minutes of receipt, and STAT imaging final reports signed within 1 hour of the study, for 90% of orders.
components: hospital-backend
qualifies: specs/flow/orders/validate-and-release-result.md specs/flow/orders/write-radiology-report.md
---
## Purpose

A STAT order means a patient's safety depends on the answer. Urgent and routine turnarounds are reporting KPIs, not quality specs.

## Scenarios

### Scenario: STAT lab

- **GIVEN** STAT lab orders over a calendar month
- **WHEN** their specimens are received in the lab
- **THEN** results are released within 60 minutes
- **MEASURE** 90th percentile of time from specimen received to result released, per calendar month
- **VERIFIED-IN** production — Prometheus and Grafana dashboard reviewed monthly

### Scenario: STAT imaging

- **GIVEN** STAT imaging orders over a calendar month
- **WHEN** their studies are performed
- **THEN** the final report is signed within 1 hour
- **MEASURE** 90th percentile of time from study available to final report signed, per calendar month
- **VERIFIED-IN** production — Prometheus and Grafana dashboard reviewed monthly
