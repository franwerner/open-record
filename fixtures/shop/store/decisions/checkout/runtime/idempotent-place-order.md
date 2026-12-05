---
title: Placing an order is idempotent
description: The place-order request carries an idempotency key, so a retried click never creates two orders.
status: accepted
serves: [specs/flow/review-and-place-order.md]
body-hash: 8d20523394d7a118a0e8ea0e2f891129d3c589393b2db407aeab1b7b731c0661
---

## Context

The place-order request is the one request in checkout that creates something and charges a card. It is
retried for reasons nobody controls: a double click, a mobile connection that drops after the request
left, a browser that resubmits on back navigation, a load balancer retry after a 30-second idle timeout.
Before this decision, about 0.3% of orders had a duplicate placed within 60 seconds, and each needed a
manual void and a support contact.

## Decision

Every `POST /checkout/{checkoutId}/orders` carries an `Idempotency-Key` header: a UUID v4 the storefront
generates once when the review step is shown, and reuses for every retry of that submission.

- The server stores the key with a SHA-256 hash of the normalised request (cart lines, shipping option,
  addresses, payment method reference) and the response, for 24 hours.
- The key is inserted in the same transaction that creates the order; a unique index on it makes a
  concurrent duplicate wait for the first request and then return its result.
- A retry with the same key and the same hash returns the stored response: the same order number and
  status, HTTP 200 instead of 201, and no second authorisation.
- The same key with a different hash answers 409 with `idempotency_key_reused`
  (`decisions/checkout/contracts/checkout-error-codes.md`).
- A request without the header is refused with 400 `idempotency_key_missing`; the public API enforces
  this as well as the storefront.

After any change on the review step (address, shipping option, card) the storefront generates a new key.

## Alternatives

- **Disable the button after the first click.** Rejected: it stops double clicks only, not network or
  proxy retries.
- **Detect duplicates by cart contents within a time window.** Rejected: two genuine identical orders
  in a minute are legitimate, and the heuristic needs a threshold someone must tune.
- **Let the payment idempotency alone prevent the double charge.** Rejected: it would still leave two
  orders, one of them unpaid.

## Consequences

- A retried click never creates a second order or a second authorisation.
- Every client of the API must generate and keep a key per submission.
- A table of keys, purged after 24 hours, adds one indexed insert to every order placement.
