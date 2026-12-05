---
title: Order confirmation delay
description: How soon after placing an order the confirmation email arrives.
status: accepted
components: [notifications]
qualifies: [specs/process/send-order-confirmation.md]
body-hash: 5be782d5f0201165b35993bde3308f9b70653f641ac702594c8eb2850e5bf94e
---

## Purpose

@actor:customer gets the confirmation email soon after placing an order, so they trust it went
through and do not order twice or contact @actor:support-agent.

## Scenarios

### Scenario: confirmation handed to the provider quickly

- **GIVEN** an order placed under normal load
- **WHEN** `order.placed` is published
- **THEN** the email provider accepts the confirmation within 30 seconds of the order being placed
- **MEASURE** p95 over a rolling 24-hour window, from order `placed_at` to the message log's `sent` time
- **VERIFIED-IN** production — notifications dashboard, panel "order confirmation: placed to sent"

### Scenario: confirmation delivered to the inbox

- **GIVEN** an order placed to a deliverable address
- **WHEN** the provider reports `delivered`
- **THEN** delivery happens within 2 minutes of the order being placed
- **MEASURE** p95 over a rolling 7-day window, from `placed_at` to the provider's `delivered` event
- **VERIFIED-IN** production — notifications dashboard, panel "order confirmation: placed to delivered"

### Scenario: sale-day peak

- **GIVEN** 30 orders per minute, sustained for 1 hour
- **WHEN** every order publishes `order.placed`
- **THEN** confirmations still reach the provider within 60 seconds
- **MEASURE** p99 over the peak hour
- **VERIFIED-IN** pre-release — nightly load test in staging, report "notifications-peak"
