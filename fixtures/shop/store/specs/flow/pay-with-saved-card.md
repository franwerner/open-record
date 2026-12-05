---
title: Pay with a saved card
description: A customer pays with a card saved on their account, kept as a provider token.
status: accepted
components: [payments, accounts]
initiated-by: [customer]
body-hash: 3eb175226d039bbac315bd1745d298bf4750d63b16af605ab6b24e0e4ddcfc64
---

## Purpose

@actor:customer pays with a card saved on their account, stored only as @actor:payment-provider's
token with its brand, last four digits and expiry.

## Main flow

1. The system lists the account's saved cards by brand, last four digits and expiry, default first.
2. @actor:customer picks a card.
3. The system asks @actor:payment-provider to authorise the order's card amount using the card's stored token, with an idempotency key.
4. @actor:payment-provider answers with an outcome and a fraud score.
5. The system records the authorisation and shows the confirmation page.

## Branches

- **[1] A card expires before the end of this month** → it is listed with a warning; an expired card cannot be picked.
- **[4] The provider asks for the CVC again** → @actor:customer types it in a hosted field and step 3 is repeated with it.
- **[4] The answer is `challenge_required`, or the score is 40 to 89** → the challenge opens as in `specs/flow/pay-by-card.md`.
- **[4] The token is no longer valid at the provider** → the card is marked unusable, removed from the list, and @actor:customer is asked for another card.

## Edge cases

- Saving a card whose provider fingerprint matches an already saved card updates the existing entry instead of adding a second.
- Removing a saved card deletes its token at the provider and its row here; orders already paid with it are unaffected.

## Scenarios

### Scenario: Paid with the default saved card

- **GIVEN** @actor:customer with a default saved card that has not expired
- **WHEN** they place an order keeping that card
- **THEN** the card is authorised through its stored token and no card details are typed

### Scenario: Token revoked at the provider

- **GIVEN** a saved card whose token @actor:payment-provider no longer accepts
- **WHEN** @actor:customer pays with it
- **THEN** the card is marked unusable, the order stays in `pending-payment`, and another card is asked for

### Scenario: Expired card cannot be chosen

- **GIVEN** a saved card that expired last month
- **WHEN** the payment step lists saved cards
- **THEN** that card is shown as expired and cannot be selected
