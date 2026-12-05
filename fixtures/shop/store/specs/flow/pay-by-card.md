---
title: Pay by card
description: A customer pays an order with a new card, with a challenge when the provider asks for one.
status: accepted
components: [payments]
initiated-by: [customer]
body-hash: be6c72cb797d153546285c190652a4555519b8b8c06638eaf76776e3f9e0e9cc
---

## Purpose

@actor:customer pays an order with a card not saved before, entered in the provider's hosted fields,
with a challenge only when @actor:payment-provider or the fraud score asks for one.

## Main flow

1. @actor:customer types the card number, expiry and CVC into the provider's hosted fields on the payment step.
2. The browser sends the card details to @actor:payment-provider and receives a single-use token.
3. The storefront sends the token, never the card details, with the place-order request.
4. The system asks @actor:payment-provider to authorise the order's card amount in the order's currency, with an idempotency key.
5. @actor:payment-provider answers with an outcome and a fraud score.
6. The system records the authorisation on the order's payment and shows the confirmation page.

## Branches

- **[1] "Save this card" is ticked** → after step 6, the provider's reusable token, brand, last four digits and expiry are saved on the account.
- **[5] The answer is `challenge_required`, or the score is 40 to 89** → the provider's challenge opens; once passed, step 6 follows.
- **[5] The challenge fails or is not completed within 15 minutes** → `payment_challenge_failed`; the order stays in `pending-payment`.
- **[5] The issuer declines** → `payment_declined` with a coarse reason; @actor:customer can try another card.
- **[5] The score is 90 or above** → the payment is refused (`specs/process/screen-orders-for-fraud.md`).

## Errors facing the actor

- `payment_declined` with `insufficient_funds`, `card_expired` or `do_not_honor`.
- `payment_unavailable` when the provider does not answer within 10 seconds and its status cannot be confirmed; the order stays `pending-payment` and is settled by the provider's webhook.

## Scenarios

### Scenario: Card authorised without a challenge

- **GIVEN** a valid card and a fraud score of 12
- **WHEN** @actor:customer places the order
- **THEN** the card is authorised for the order's total and no challenge is shown

### Scenario: Challenge passed

- **GIVEN** @actor:payment-provider answers `challenge_required`
- **WHEN** @actor:customer completes the challenge in the provider's modal
- **THEN** the payment is authorised and the confirmation page is shown

### Scenario: Card details never reach the platform

- **GIVEN** any card payment
- **WHEN** the place-order request reaches the server
- **THEN** it carries only the provider's token, and no log or table holds the card number or CVC
