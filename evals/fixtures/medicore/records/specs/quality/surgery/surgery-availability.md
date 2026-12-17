title: Surgery availability
description: At least 99.99% of surgery requests succeed per calendar month, 24/7.
components: hospital-backend staff-web
qualifies: specs/flow/surgery/record-anesthesia.md specs/flow/surgery/perform-safety-checklist.md specs/flow/surgery/view-or-board.md
---
## Purpose

Operations happen around the clock; an outage sends the OR to paper.

## Scenarios

### Scenario: monthly availability

- **GIVEN** a calendar month of production traffic, 24/7
- **WHEN** OR staff use surgery functions
- **THEN** at least 99.99% of requests succeed
- **MEASURE** successful requests divided by all surgery requests, per calendar month
- **VERIFIED-IN** production — SLO in Prometheus and Grafana, Alertmanager pages the on-call
