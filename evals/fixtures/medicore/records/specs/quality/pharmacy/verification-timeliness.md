title: Verification timeliness
description: New orders reach the verification queue within 10 s (p99), and 95% of STAT orders are verified within 30 minutes.
components: hospital-backend
qualifies: specs/flow/pharmacy/verify-prescription.md
---
## Purpose

Verification is a safety step that must not delay urgent treatment.

## Scenarios

### Scenario: queue freshness

- **GIVEN** production traffic
- **WHEN** an order is signed
- **THEN** it appears in the verification queue within 10 s
- **MEASURE** p99 of time from signing to visible in the queue, per day
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call

### Scenario: STAT verification

- **GIVEN** STAT orders over a calendar month
- **WHEN** they are signed
- **THEN** a @actor:pharmacist verifies them within 30 minutes
- **MEASURE** share of STAT orders verified within 30 minutes, per calendar month, target 95%
- **VERIFIED-IN** production — Prometheus and Grafana dashboard reviewed monthly
