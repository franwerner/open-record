---
title: Every external call in checkout has a timeout
description: Each call checkout makes to an outside service has its own timeout and a defined fallback.
status: accepted
serves: [specs/quality/checkout-latency.md]
body-hash: 07e8b5536a0d63a34d048457b7b86b8d82e1a8b6cacb40e61ca0044da90cd10a
---

## Context

Placing an order touches up to five outside services: address verification, rates from each
@actor:carrier, the tax service, @actor:payment-provider and, through it, fraud scoring. Before this decision none of the calls had
its own timeout, and during a 20-minute tax service slowdown every checkout hung for the default 30
seconds and the checkout request pool filled up. Checkout's latency target is in
`specs/quality/checkout-latency.md`; it can only hold if no single dependency can spend all of it.

## Decision

Every call checkout makes to an outside service has its own timeout and a defined fallback. No call
retries inside the request.

| Call | Timeout | When it does not answer in time |
| --- | --- | --- |
| Address verification | 1 s | Local format check decides; address marked `unverified` |
| Rates from each @actor:carrier | 2 s | Options of the late one are left out; with none left, flat-rate table |
| Tax service | 800 ms | Fallback rate table; order marked `tax_estimated` |
| Authorisation at @actor:payment-provider | 10 s | Status asked with the same idempotency key; still unknown, order stays `pending-payment` |
| Status query after a timeout | 3 s | Order stays `pending-payment`; the provider's webhook settles it |

- Rate calls run in parallel; the address step answers once all carriers answered or timed out.
- Each adapter enforces its timeout itself, and every fallback use is logged with the call name and
  counted per minute.
- A circuit breaker per dependency opens after 50% of calls fail in 30 seconds with at least 20 calls,
  and sends calls straight to the fallback for 60 seconds.

## Alternatives

- **One global request timeout.** Rejected: a slow tax service would use the time payment needs.
- **Retry inside the request.** Rejected: retries multiply the wait and the load on a struggling service.
- **Fail checkout on any dependency timeout.** Rejected: an outage in any vendor would stop every sale.

## Consequences

- Checkout keeps answering when a vendor is slow, with degraded but defined results.
- Each fallback is a second path that must be tested and kept current.
- Orders may carry `unverified` addresses or estimated tax during an outage.
