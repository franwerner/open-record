---
title: Deliver webhooks
description: Domain events a merchant subscribed to are posted, signed, to their webhook URLs.
status: accepted
components: [notifications]
initiated-by: [event-bus]
body-hash: a0abe98950fd25611a557e2c7e53b175ecf51b8c43c642108d41834a59b5b46f
---

## Purpose

@actor:merchant's systems receive, signed, every domain event they subscribed to, at the URLs they
configured.

## Trigger

@actor:event-bus delivers a domain event of a type that at least one `enabled` webhook endpoint
subscribes to.

## Main flow

1. The notifications consumer receives the event and drops it if its event id was already
   processed.
2. It finds every `enabled` endpoint subscribed to the event type.
3. For each endpoint, it builds the payload in that endpoint's API version: event id, type,
   `occurred_at` and the resource as the public API would return it.
4. It writes a webhook delivery row `queued` and enqueues a `deliver-webhook` job, in one
   transaction per event.
5. A worker signs the body with the endpoint's secret and sets `Shopfront-Signature`,
   `Shopfront-Event-Id` and `Shopfront-Event-Type`.
6. The worker posts the body to the URL with a 10-second timeout, following no redirects.
7. A response from 200 to 299 marks the delivery `delivered`; anything else records the attempt
   and marks it `failed` with its next attempt time.

## Edge cases

- Deliveries to one endpoint are independent: a slow endpoint never delays another.
- An endpoint disabled while a job waits makes that delivery `abandoned` instead of sent.
- Response bodies are read up to 1 KB and then discarded.

## Scenarios

### Scenario: subscribed endpoint receives the event

- **GIVEN** an `enabled` endpoint subscribed to `order.placed`
- **WHEN** `order.placed` for order 10234 is published
- **THEN** the endpoint receives one signed POST with that event id and the delivery is `delivered`

### Scenario: unsubscribed endpoint gets nothing

- **GIVEN** an endpoint subscribed only to `stock.low`
- **WHEN** `order.placed` is published
- **THEN** no delivery is created for it

### Scenario: failing endpoint is scheduled for retry

- **GIVEN** an endpoint that answers `503`
- **WHEN** a delivery to it is attempted
- **THEN** the delivery is `failed` with its next attempt one minute later
