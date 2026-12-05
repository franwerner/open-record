---
title: Handle a payment webhook
description: The payment provider reports a payment event, which is verified, deduplicated and applied.
status: accepted
components: [payments]
initiated-by: [payment-provider]
body-hash: f0eab07a8f566868282078994c84108a6fd9e8e12617369e434b291b45aebd76
---

## Purpose

Events @actor:payment-provider reports on its own (authorisations settled late, refunds confirmed,
disputes opened) are applied to Shopfront's payments exactly once, and only when genuine.

## Trigger

@actor:payment-provider posts an event to `POST /webhooks/payments`.

## Main flow

1. The handler reads the raw body and the signature and timestamp headers.
2. The handler verifies the HMAC-SHA256 signature over the timestamp and raw body, and that the timestamp is within 5 minutes.
3. The handler inserts the event id into the processed events, together with the raw event, in one transaction.
4. The handler answers 200 to the provider, within 2 seconds of receiving the request.
5. A job maps the event to a Shopfront payment or refund by the provider's reference.
6. The job appends the matching payment event, or moves the refund's status, if the transition is allowed from the current state.
7. The job publishes the resulting domain event, such as `payment.authorised` or `refund.succeeded`, through the outbox.

## Edge cases

- An invalid signature or a stale timestamp answers 400 and stores nothing.
- An event id already processed answers 200 and stops at step 3.
- An event whose transition is not allowed from the current state (a late `authorised` after `captured`) is stored, not applied, and flagged for review.
- An event for an unknown provider reference is kept and retried for 1 hour, then raises an alert.
- A `dispute.opened` event flags the order and creates a task for @actor:support-agent with the response deadline.

## Scenarios

### Scenario: Refund confirmed

- **GIVEN** a refund in `submitted`
- **WHEN** a signed `refund.succeeded` event for it arrives
- **THEN** the refund moves to `succeeded` and `refund.succeeded` is published

### Scenario: Forged webhook

- **GIVEN** a request with a signature made under the wrong secret
- **WHEN** it reaches the webhook endpoint
- **THEN** it is answered 400 and no payment changes

### Scenario: Duplicate delivery

- **GIVEN** an event already processed
- **WHEN** @actor:payment-provider delivers it again
- **THEN** it is answered 200 and nothing is appended a second time
