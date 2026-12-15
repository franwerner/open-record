title: Orders availability
description: At least 99.99% of orders and results requests succeed per calendar month, 24/7.
components: hospital-backend staff-web
qualifies: specs/flow/orders/place-order.md specs/flow/orders/validate-and-release-result.md specs/flow/orders/review-and-acknowledge-results.md
---
## Purpose

Labs and imaging run 24/7; without orders, care stalls.

## Scenarios

### Scenario: monthly availability

- **GIVEN** a calendar month of production traffic, 24/7
- **WHEN** clinicians and lab and imaging staff use orders and results
- **THEN** at least 99.99% of requests succeed
- **MEASURE** successful requests divided by all orders requests, per calendar month
- **VERIFIED-IN** production — SLO in Prometheus and Grafana, Alertmanager pages the on-call
