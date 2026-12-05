---
title: Payment availability
description: How often a card payment can be completed.
status: accepted
components: [payments]
qualifies: [specs/flow/pay-by-card.md]
body-hash: 43c614beb92126b70c68ccfb0c2d85c1784fc609b020d5ef216c46d5f0f0141c
---

## Purpose

Says how often a card payment can be completed, counting failures caused by the platform or
@actor:payment-provider, not those decided by the card's issuer or the person paying.

## Scenarios

### Scenario: Monthly availability

- **GIVEN** card payment attempts over a calendar month
- **WHEN** they are counted, leaving out issuer declines and challenges failed or abandoned by the person paying
- **THEN** at least 99.9% of them end authorised
- **MEASURE** share of counted attempts ending `authorised`, per calendar month, about 43 minutes of full outage allowed
- **VERIFIED-IN** production — payments SLO dashboard, "card payment availability"

### Scenario: Provider outage noticed

- **GIVEN** @actor:payment-provider failing or timing out on more than 5% of attempts
- **WHEN** this lasts 5 minutes
- **THEN** the on-call engineer is paged
- **MEASURE** time from the start of the failure burst to the page, under 10 minutes
- **VERIFIED-IN** production — alert history of "provider errors"
- **VERIFIED-IN** manual — quarterly game day that blocks the provider in staging

### Scenario: Unknown outcomes settled

- **GIVEN** authorisations that time out and end `unknown`
- **WHEN** the status query and the provider's webhooks settle them
- **THEN** none stays unknown for more than 1 hour
- **MEASURE** maximum age of a payment in an unknown outcome, checked every 5 minutes
- **VERIFIED-IN** production — payments dashboard, "unsettled authorisations"
