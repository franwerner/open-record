title: Billing availability
description: Cashier and check-in billing succeed for 99.95% of requests per month; back-office billing for 99.9%.
components: hospital-backend staff-web
qualifies: specs/flow/billing/settle-at-check-in.md specs/flow/billing/collect-payment.md specs/flow/billing/review-patient-account.md
---
## Purpose

The desk stops when check-in billing stops; back-office work can wait a little longer.

## Scenarios

### Scenario: desk

- **GIVEN** a calendar month of production traffic
- **WHEN** receptionists and cashiers settle check-ins and take payments
- **THEN** at least 99.95% of requests succeed
- **MEASURE** successful requests divided by all desk billing requests, per calendar month
- **VERIFIED-IN** production — SLO in Prometheus and Grafana, Alertmanager pages the on-call

### Scenario: back office

- **GIVEN** a calendar month of production traffic
- **WHEN** billing clerks review accounts, submit claims and manage debt
- **THEN** at least 99.9% of requests succeed
- **MEASURE** successful requests divided by all back-office billing requests, per calendar month
- **VERIFIED-IN** production — SLO in Prometheus and Grafana
