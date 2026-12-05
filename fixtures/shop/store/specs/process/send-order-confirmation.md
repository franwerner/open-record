---
title: Send the order confirmation
description: When an order is placed, the customer receives a confirmation email with its summary.
status: accepted
components: [notifications, orders]
initiated-by: [event-bus]
body-hash: ffacbb4bae8b35004355353729fbcb6d7656dbf8a087c7af2ec4d3db2279f40a
---

## Purpose

Every order placed by @actor:customer or @actor:guest produces one confirmation email, as proof of purchase.

## Trigger

@actor:event-bus delivers `order.placed`, published by the orders component through its outbox when
the order is placed and its card authorised.

## Main flow

1. The notifications consumer receives `order.placed` and drops it if its event id was already
   processed.
2. It loads the order summary from the orders public interface: number, lines, quantities, prices,
   discounts, shipping, taxes and total in minor units with their currency, shipping address,
   chosen shipping option and its delivery estimate.
3. It picks the recipient: the account email of @actor:customer, or the email @actor:guest gave at
   checkout, and the order's language.
4. It writes a message log row for template `order-confirmation` at its current version, and
   enqueues a `send-email` job in the same transaction.
5. A worker renders the email, formatting amounts in the order's currency and locale.
6. The worker sends it through the email provider and marks the row `sent`; provider callbacks
   later mark it `delivered`, `bounced` or `complained`.

## Edge cases

- Only one confirmation is ever sent per order: the message log has a unique key on order id and
  template key.
- An address on the suppression list gets no email; the row is marked `suppressed`.
- Marketing preferences are ignored: the confirmation is transactional.

## Scenarios

### Scenario: order without an account confirmed

- **GIVEN** @actor:guest placed order 10234 giving `ana@example.com`
- **WHEN** `order.placed` for 10234 arrives
- **THEN** one email with the order summary is sent to `ana@example.com` and logged with its template version

### Scenario: duplicate event sends once

- **GIVEN** a confirmation already sent for order 10234
- **WHEN** `order.placed` for 10234 arrives again
- **THEN** no second email is sent

### Scenario: provider unavailable

- **GIVEN** the email provider answers with errors for 10 minutes
- **WHEN** the confirmation job runs
- **THEN** the job is retried with backoff and the email is sent once the provider recovers
