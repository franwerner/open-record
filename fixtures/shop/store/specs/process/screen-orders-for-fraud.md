---
title: Screen orders for fraud
description: "The provider's fraud score decides whether an order proceeds, is held for review or is refused."
status: accepted
components: [payments, orders]
initiated-by: [payment-provider]
body-hash: 146ededaff652ba1715e1e60713e04fcf51bb05e01b884d491b910a9914c992c
---

## Purpose

Each order is let through, held for a person to look at, or refused, according to the fraud score
@actor:payment-provider returns with its authorisation.

## Trigger

@actor:payment-provider answers an authorisation request with an outcome and a fraud score from 0 to 99.

## Main flow

1. Payments reads the fraud score and the provider's risk reasons from the authorisation answer.
2. Payments records the score and the reasons on the payment.
3. Payments decides by the score: below 40 proceed, 40 to 74 proceed after a challenge, 75 to 89 proceed after a challenge and hold the order, 90 and above refuse.
4. Payments tells orders the decision through `payment.screened`.
5. Orders releases the order to fulfilment, keeps it `on-hold` for review, or cancels it, as decided.

## Edge cases

- A held order is not picked. @actor:support-agent reviews it within one business day and releases it or cancels it, which voids the authorisation.
- A held order not reviewed within 48 hours is cancelled and its stock released.
- A refused order's authorisation, if one was granted, is voided at once; @actor:customer sees `payment_declined` with no mention of fraud.
- The thresholds are settings; a change applies to authorisations made after it.

## Scenarios

### Scenario: Low score proceeds

- **GIVEN** an authorisation with a fraud score of 18
- **WHEN** it is screened
- **THEN** the order goes to fulfilment without a challenge or a hold

### Scenario: High score held for review

- **GIVEN** an authorisation with a fraud score of 81 whose challenge was passed
- **WHEN** it is screened
- **THEN** the order is `on-hold` and appears in the review queue of @actor:support-agent

### Scenario: Very high score refused

- **GIVEN** an authorisation with a fraud score of 94
- **WHEN** it is screened
- **THEN** the order is cancelled, any authorisation is voided, and `payment_declined` is shown
