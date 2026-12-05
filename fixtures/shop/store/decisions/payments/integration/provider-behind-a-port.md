---
title: One payment provider behind a port
description: The platform uses one payment provider, reached only through a payments port, so a second one could be added.
status: accepted
serves: [specs/flow/pay-by-card.md]
depends-on: [decisions/platform/structure/ports-and-adapters.md]
body-hash: 5ac46ed946163419b178458da769ee20c803425663d3bcd26e7f251b7edb4f36
---

## Context

Shopfront takes card payments through one @actor:payment-provider. Its SDK exposes its own objects
(payment intents, charges, events) with its own status names, and the first prototype used them
directly in checkout and orders. Changing provider, or adding a second for a market where the first is
weak, would have meant touching every component that handles money. The architecture puts every
outside service behind a port owned by the component that needs it
(`decisions/platform/structure/ports-and-adapters.md`).

## Decision

The platform uses one @actor:payment-provider, reached only through a `PaymentGateway` port owned by the
payments component.

- The port has six operations: `authorise`, `capture`, `void`, `refund`, `getStatus` and
  `parseWebhook`. They take and return Shopfront types: amounts in minor units with an ISO 4217 code,
  Shopfront payment and refund ids, and a small set of outcomes (`approved`, `declined`,
  `challenge_required`, `failed`, `unknown`).
- One adapter implements the port for the current provider. It is the only code that imports the
  provider's SDK, knows its status names or its error codes.
- No other component calls the port: checkout and orders ask payments, through its public interface
  and events, to authorise, capture, void and refund.
- The provider's ids are stored as opaque references next to Shopfront's own ids.
- A fake adapter implements the port in tests, with scripted declines, challenges and timeouts.

## Alternatives

- **Call the provider's SDK directly.** Rejected: provider concepts would spread across components.
- **Two providers now, with routing.** Rejected: twice the integration and certification work for no
  current need.
- **A payment orchestration service.** Rejected: another vendor and fee for one provider.

## Consequences

- Adding a second provider is one new adapter plus a routing rule, not a rewrite.
- Provider features the port does not model (wallet buttons, instalments) need the port to grow first.
- Mapping the provider's statuses to Shopfront's outcomes is a place where bugs hide, and the fake
  adapter must stay faithful to the real one.
