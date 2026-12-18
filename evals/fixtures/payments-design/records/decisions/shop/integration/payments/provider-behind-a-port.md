title: The payment provider sits behind a port
description: Payments code talks to the payment provider only through the PaymentProvider interface in src/payments/provider; the adapter is the only code that knows the provider's API.
---
## Context

The provider may change, and its API leaks into every caller if they use it directly.

## Decision

Payments code calls the provider only through the PaymentProvider interface; one adapter implements it.

## Alternatives

Calling the provider SDK from handlers was dropped: a provider change would touch every handler.

## Consequences

A new provider operation is a new PaymentProvider method and an adapter change.
