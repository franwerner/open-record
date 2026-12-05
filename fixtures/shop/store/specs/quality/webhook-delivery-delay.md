---
title: Webhook delivery delay
description: "How soon after an event a merchant's webhook receives it."
status: accepted
components: [notifications]
qualifies: [specs/process/deliver-webhooks.md]
body-hash: 95f58ae9c2fc04dbb87262d8464ef5aadf174c1d35908558f69535675b14ba58
---

## Purpose

@actor:merchant's systems hear about an event a few seconds after it happens, so integrations such as
an ERP or a fulfilment tool act on current data.

## Scenarios

### Scenario: healthy endpoint receives the event quickly

- **GIVEN** an `enabled` endpoint that answers `200` in under 1 second
- **WHEN** a subscribed event is committed
- **THEN** the endpoint receives it within 5 seconds
- **MEASURE** p95 over a rolling 24-hour window, from the event's `occurred_at` to the first successful attempt, healthy endpoints only
- **VERIFIED-IN** production — notifications dashboard, panel "webhooks: event to delivered"

### Scenario: slow endpoint does not delay others

- **GIVEN** one endpoint that times out after 10 seconds on every attempt
- **WHEN** 100 events per minute are published to it and to 5 healthy endpoints
- **THEN** the healthy endpoints still receive each event within 5 seconds
- **MEASURE** p95 over a 30-minute run
- **VERIFIED-IN** pre-release — nightly webhook load test in staging, report "webhooks-isolation"

### Scenario: burst of events

- **GIVEN** a bulk import that publishes 5,000 `product.updated` events in 2 minutes
- **WHEN** 3 endpoints subscribe to them
- **THEN** every delivery to a healthy endpoint completes within 60 seconds of its event
- **MEASURE** p99 over the burst
- **VERIFIED-IN** pre-release — nightly webhook load test in staging, report "webhooks-burst"
