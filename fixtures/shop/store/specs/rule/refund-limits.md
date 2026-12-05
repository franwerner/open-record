---
title: Refund limits
description: How much may be refunded, by whom, and against which payments.
status: accepted
components: [payments, orders]
body-hash: 6f914611a2616157f08de3ab2221350b60c40b256b7fb4458def9efb61287bd2
---

## Purpose

Says how much may be refunded, by whom, against which payments and until when, so money goes back only
within what was taken and with the right authority.

## Rule

- Only a captured amount is refunded. An authorisation not captured is voided or reduced instead.
- A refund points at one capture; the total of its succeeded and in-progress refunds never exceeds the
  capture's amount.
- A refund goes to the card that paid, in the capture's currency. Money returned in any other form is
  store credit.
- @actor:support-agent, with the `support` role, may refund up to 500.00 per refund in the order's currency (50,000 minor units),
  and up to 2,000.00 per day in total. Above either, the refund waits for @actor:merchant to approve it.
- @actor:merchant with the `owner` or `manager` role may refund any amount within what the captures have left.
- A refund can be made up to 180 days after its capture, the limit @actor:payment-provider accepts.
  Later, only store credit can be granted.
- Store credit granted with reason `refund_as_credit` counts against the same refundable amount as a
  card refund.

## Scenarios

### Scenario: Refund within the agent's limit

- **GIVEN** a capture of 300.00 EUR with nothing refunded
- **WHEN** @actor:support-agent refunds 120.00 EUR
- **THEN** the refund is submitted without approval

### Scenario: Refund above the agent's limit

- **GIVEN** a capture of 900.00 EUR
- **WHEN** @actor:support-agent refunds 600.00 EUR
- **THEN** the refund waits for @actor:merchant to approve it

### Scenario: Capture too old

- **GIVEN** a capture made 200 days ago
- **WHEN** a refund is requested against it
- **THEN** the refund is refused and store credit is offered instead

### Scenario: Over-refund prevented

- **GIVEN** a capture of 50.00 EUR with 45.00 EUR refunded
- **WHEN** a refund of 10.00 EUR is requested
- **THEN** it is refused and 5.00 EUR is shown as the maximum
