title: Result and study delivery timeliness
description: Analyzer results await validation within 30 s, released results are visible within 10 s, critical alerts are pushed within 30 s, and available studies reach the reporting worklist within 1 min, each for 99%.
components: hospital-backend integration nurse-mobile
qualifies: specs/process/orders/receive-analyzer-results.md specs/flow/orders/validate-and-release-result.md specs/process/orders/notify-critical-result.md specs/process/orders/receive-study-available.md
---
## Purpose

Every minute between a result existing and a clinician seeing it is time lost for the patient.

## Scenarios

### Scenario: analyzer result

- **GIVEN** production traffic
- **WHEN** a @actor:lab-analyzer result message reaches the integration engine
- **THEN** the result is awaiting validation within 30 s
- **MEASURE** p99 of time from message received to result stored, per day
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call

### Scenario: released result visible

- **GIVEN** production traffic
- **WHEN** a result is released
- **THEN** it appears in the results inbox and on the timeline within 10 s
- **MEASURE** p99 of time from release to visible, per day
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call

### Scenario: critical alert

- **GIVEN** production traffic
- **WHEN** a critical result is released
- **THEN** the push alert reaches the responsible clinician within 30 s
- **MEASURE** p99 of time from release to push delivered, per day
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call

### Scenario: study on worklist

- **GIVEN** production traffic
- **WHEN** @actor:pacs reports a study available
- **THEN** it is on the reporting worklist within 1 minute
- **MEASURE** p99 of time from message received to on worklist, per day
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call
