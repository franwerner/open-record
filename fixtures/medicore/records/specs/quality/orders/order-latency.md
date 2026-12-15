title: Order placement latency
description: Placing an order completes within 1 s at p95.
components: hospital-backend staff-web
qualifies: specs/flow/orders/place-order.md specs/flow/orders/place-order-set.md
---
## Purpose

Ordering happens many times per encounter.

## Scenarios

### Scenario: placement

- **GIVEN** normal ordering load across the network
- **WHEN** a @actor:physician places an order
- **THEN** it is placed within 1 s
- **MEASURE** p95 of server response time over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production
