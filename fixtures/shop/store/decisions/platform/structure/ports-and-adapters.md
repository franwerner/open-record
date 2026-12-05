---
title: Ports and adapters
description: Every outside service is reached through a port owned by the component that needs it, with an adapter behind it.
status: accepted
depends-on: [decisions/platform/structure/modular-monolith.md]
body-hash: 2af5f7ab43516514f9ab334b50248380f4220ad465f45e1762b268e62129b52a
---

## Context

Shopfront depends on outside services: the @actor:payment-provider, a transactional email
provider, an SMS provider, the search engine, @actor:carrier tracking APIs and a tax rates service.
Each has its own SDK, error model and test sandbox. Code that calls an SDK directly from business
logic is hard to test without the network, and replacing a provider means editing every place
that used it. Inside the modular monolith (`decisions/platform/structure/modular-monolith.md`), it
also has to be clear which module owns each integration.

## Decision

Every outside service is reached through a port owned by the component that needs it, with an
adapter behind it.

- A port is an interface written in the component's own terms: `PaymentGateway` in `payments`,
  `EmailSender` and `SmsSender` in `notifications`, `SearchIndex` in `catalog`, `CarrierTracking`
  in `orders`, `TaxRates` in `checkout`.
- The adapter translates to the provider: API calls, credentials, payload formats and error codes.
  It maps every provider error to the port's own failure types (for example `declined`,
  `unavailable`, `rejected`).
- Only the owning component uses its port. Another component that needs the capability calls the
  owner's public interface, never the port.
- Each port has an in-memory fake used by tests, and a contract test suite that both the fake and
  the real adapter pass; the real adapter runs it against the provider's sandbox nightly.
- Provider SDKs may be imported only in adapter packages; the architecture test enforces it.

## Alternatives

- **Call SDKs directly from services.** Rejected: business tests would need the network, and SDK
  types would leak into domain code.
- **One shared integrations module for every provider.** Rejected: it would become a module that
  every other module depends on, and no team would own it.
- **A generic HTTP client wrapper instead of ports.** Rejected: it hides transport, not the
  provider's concepts, so the business code would still speak the provider's language.

## Consequences

- Each integration costs an interface, an adapter, a fake and a contract suite.
- Replacing a provider, or adding a second one, touches one adapter.
- Business tests run in seconds with no network access.
