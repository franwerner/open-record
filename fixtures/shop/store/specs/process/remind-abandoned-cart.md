---
title: Remind about an abandoned cart
description: A customer who left items in the cart is reminded by email once.
status: accepted
components: [cart, notifications]
initiated-by: [scheduler]
body-hash: e836829fd700215fe41310c968877be8e68fad258866383e535822d7fc4866a4
---

## Purpose

Send @actor:customer who left available items in a cart one reminder email, with marketing consent,
to bring them back to it.

## Trigger

@actor:scheduler starts the job every hour, at minute 15.

## Main flow

1. The job reads from `carts:by_updated` the carts whose last change is between 24 and 48 hours old.
2. The job keeps carts in state `abandoned` that have an owner, at least one available line, and no
   `reminded_at`.
3. The job asks the accounts component whether the owner has a verified email and marketing email
   consent, and when they last got a reminder.
4. The job drops carts whose owner lacks consent or received a reminder in the last 7 days.
5. For each remaining cart, in one Redis transaction, the job sets `reminded_at` and enqueues an
   `abandoned_cart_reminder` email job with the cart id.
6. The notifications component renders the email with up to three items at their current prices and a
   link to the cart, and sends it.
7. The job counts each reminder in `cart_reminder_sent_total`.

## Edge cases

- The cart is changed, converted or emptied between enqueue and sending: the notifications component
  re-reads it and drops the email if it no longer has available lines or is `converted`.
- Consent is withdrawn between enqueue and sending: the email is dropped at sending time.
- Carts of @actor:guest have no owner and are never reminded.
- A cart changed again after its reminder keeps `reminded_at` and is never reminded twice.

## Scenarios

### Scenario: One reminder with consent

- **GIVEN** a cart of @actor:customer with consent, 2 available lines and no change for 30 hours
- **WHEN** the job runs
- **THEN** one reminder email is sent and the cart's `reminded_at` is set

### Scenario: No consent, no email

- **GIVEN** the same cart, but the owner has not opted in to marketing email
- **WHEN** the job runs
- **THEN** no email is sent and `reminded_at` stays empty

### Scenario: Never a second reminder

- **GIVEN** a cart reminded 3 days ago, changed since, and idle for 30 hours again
- **WHEN** the job runs
- **THEN** no email is sent
