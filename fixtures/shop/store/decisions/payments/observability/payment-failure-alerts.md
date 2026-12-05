---
title: Payment failure rate is alerted on
description: An alert fires when the share of failed payments over 15 minutes exceeds twice its usual level.
status: accepted
serves: [specs/quality/payment-availability.md]
body-hash: c2d592369d7e99df445dbaf2d15c6105b4f88c7eece325fddadde800452d3344
---

## Context

Card payments fail for many ordinary reasons: insufficient funds, a mistyped expiry, a refused challenge.
On a normal day 6 to 9% of payment attempts fail, and that share moves with the hour and the day of the
week. A real problem (a provider incident, a broken release of the card form, an issuer outage in one
country) shows as a jump in that share. A fixed threshold either fires every Friday evening or misses a
tripling at night. Payment availability is set in `specs/quality/payment-availability.md`.

## Decision

An alert fires when the share of failed payments over 15 minutes exceeds twice its usual level.

- A failed payment attempt is an authorisation that ends `declined`, `failed` or `unknown`, or a
  challenge that fails. Attempts abandoned before submission are not counted.
- The usual level is the median failure share of the same 15-minute slot of the week over the previous
  four weeks.
- The alert fires when the last 15 minutes are above twice that level, with at least 30 attempts in the
  window, so a quiet night of three attempts does not page anyone. It is evaluated every minute.
- It pages the on-call engineer and posts to the payments channel, with the failure share split by
  outcome, card brand, country and provider error category, and a link to the provider's status page.
- A second alert fires when @actor:payment-provider answers `failed` or times out on more than 5% of
  attempts over 5 minutes, whatever the usual level, because that is the provider, not the cards.
- Both alerts resolve after 15 minutes back under the threshold.

## Alternatives

- **A fixed threshold, such as 15%.** Rejected: fires on busy evenings and misses night-time incidents.
- **Alert on every provider error.** Rejected: individual errors are normal and would page constantly.
- **Rely on the provider's status page.** Rejected: it covers the provider's outages, not ours.

## Consequences

- A payment incident is noticed within about 15 minutes, day or night.
- The baseline needs four weeks of data; after a big change (a new market) it is wrong for a while and
  the alert can be noisy.
- A slow degradation that doubles over weeks moves the baseline with it and is not caught here.
