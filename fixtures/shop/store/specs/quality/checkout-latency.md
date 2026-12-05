---
title: Checkout latency
description: How fast placing an order answers under normal and peak load.
status: accepted
components: [checkout]
qualifies: [specs/flow/review-and-place-order.md]
body-hash: 0e4c4535d62c3b4d3ae14bb46848c3cb1ff1fed4ce639c71c1781527e8afba07
---

## Purpose

Says how fast placing an order answers, from pressing "place order" to the confirmation page, under
normal and peak load, external calls included.

## Scenarios

### Scenario: Normal load

- **GIVEN** 50 orders placed per minute, the store's usual weekday peak
- **WHEN** @actor:customer places an order with a card that needs no challenge
- **THEN** the confirmation page answers within 2 seconds
- **MEASURE** p95 of the place-order request duration, server side, over each hour
- **VERIFIED-IN** production — checkout dashboard, panel "place order p95"
- **VERIFIED-IN** pre-release — nightly load test in staging against the sandbox of @actor:payment-provider

### Scenario: Peak load

- **GIVEN** 500 orders placed per minute, ten times the usual peak, as on a sale launch
- **WHEN** orders are placed continuously for 30 minutes
- **THEN** placing an order answers within 4 seconds and no request fails for lack of capacity
- **MEASURE** p99 of the place-order request duration and error rate over the 30-minute run
- **VERIFIED-IN** pre-release — quarterly peak load test in staging, report in the release notes

### Scenario: Slow tax service

- **GIVEN** the tax service answering after 3 seconds
- **WHEN** @actor:customer places an order
- **THEN** the order is placed with fallback rates and the request still answers within 2 seconds
- **MEASURE** p95 of the place-order request duration while the tax fallback is active
- **VERIFIED-IN** pre-release — fault-injection suite in staging, scenario "tax timeout"
