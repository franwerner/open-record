title: MAR availability
description: At least 99.99% of MAR requests succeed per calendar month, 24/7.
components: medication-administration nurse-mobile
qualifies: specs/flow/medication-administration/administer-dose.md specs/flow/medication-administration/view-administration-worklist.md
---
## Purpose

MAR is online-only; when it is down every ward falls back to paper.

## Scenarios

### Scenario: monthly availability

- **GIVEN** a calendar month of production traffic, 24/7
- **WHEN** nurses and physicians use MAR
- **THEN** at least 99.99% of requests succeed
- **MEASURE** successful requests divided by all MAR requests, per calendar month
- **VERIFIED-IN** production — SLO in Prometheus and Grafana, Alertmanager pages the on-call
