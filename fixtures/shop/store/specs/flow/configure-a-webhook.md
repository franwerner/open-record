---
title: Configure a webhook
description: A merchant registers a URL and the events to be posted to it.
status: accepted
components: [notifications]
initiated-by: [merchant]
body-hash: 5dc3e80f4ab6c899aa74fbbf8eed2a7eb1b428e9def6a4965d13ef520df17509
---

## Purpose

@actor:merchant registers a URL to receive chosen domain events, so their own systems learn about
orders, shipments and stock changes as they happen.

## Main flow

1. @actor:merchant opens Settings › Webhooks in the back office and chooses "Add endpoint".
2. @actor:merchant enters an HTTPS URL, a description and the events to send, such as `order.placed`,
   `order.cancelled`, `shipment.dispatched` and `stock.low`.
3. The platform checks the URL: HTTPS, a public host that does not resolve to a private or loopback
   address, and no more than 10 endpoints for the store.
4. The platform creates the endpoint as `enabled` with a new signing secret.
5. The page shows the secret, prefixed `whsec_`, once, with an example of verifying the
   `Shopfront-Signature` header.
6. The platform sends a `ping` event to the URL and shows its response status and time.

## Branches

- **[6] The ping fails or times out after 10 seconds** → the endpoint stays `enabled`, and the page
  shows the failure and a "Send ping again" button.
- **[2] @actor:merchant edits an existing endpoint** → URL and events change for deliveries queued from
  then on; the secret stays the same.

## Edge cases

- Rotating the secret issues a new one and keeps the old one valid for 24 hours.
- A `disabled` endpoint can be re-enabled here; it receives new events only.
- Choosing no event is allowed and sends nothing until events are chosen.

## Errors facing the actor

- An `http://` URL: "Webhook URLs must use HTTPS."
- A private address: "This URL points to a private network and cannot receive webhooks."
- An eleventh endpoint: "A store can have at most 10 webhook endpoints."

## Scenarios

### Scenario: endpoint created and secret shown once

- **GIVEN** a store with 2 webhook endpoints
- **WHEN** @actor:merchant adds `https://erp.example.com/hooks` for `order.placed`
- **THEN** the endpoint is `enabled`, its secret is shown once, and a `ping` is sent to the URL

### Scenario: private address refused

- **GIVEN** a URL whose host resolves to `10.0.0.5`
- **WHEN** @actor:merchant saves the endpoint
- **THEN** it is refused and no endpoint is created
