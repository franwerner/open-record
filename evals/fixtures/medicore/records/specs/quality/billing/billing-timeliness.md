title: Billing timeliness
description: Charges land within 1 minute of the clinical event, boletas are printable within 5 s of payment, portal payments are applied within 30 s of confirmation, and the nightly ERP export finishes by 06:00.
components: hospital-backend integration
qualifies: specs/process/billing/capture-charges.md specs/flow/billing/collect-payment.md specs/flow/billing/pay-in-portal.md specs/process/billing/export-finance-to-erp.md
---
## Purpose

Money must follow care closely and reliably.

## Scenarios

### Scenario: charge capture

- **GIVEN** production traffic
- **WHEN** a charging clinical event is published
- **THEN** the charge is on the account within 1 minute
- **MEASURE** p99 of time from event to charge, per day
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call

### Scenario: boleta at the desk

- **GIVEN** production traffic
- **WHEN** the @actor:cashier records a payment
- **THEN** the boleta can be printed within 5 s
- **MEASURE** p95 of time from payment recorded to boleta printable, per day
- **VERIFIED-IN** production — Prometheus and Grafana

### Scenario: portal payment

- **GIVEN** production traffic
- **WHEN** the @actor:payment-gateway confirms a payment
- **THEN** it is applied to the balance within 30 s
- **MEASURE** p99 of time from confirmation to applied, per day
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call

### Scenario: ERP export

- **GIVEN** the nightly export
- **WHEN** it runs
- **THEN** it finishes by 06:00
- **MEASURE** completion time of each run
- **VERIFIED-IN** production — Prometheus and Grafana, Alertmanager pages the on-call
