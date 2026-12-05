---
title: Check out as a guest
description: A guest places an order giving only an email address, with no account.
status: accepted
components: [checkout]
initiated-by: [guest]
body-hash: 1ce18a046e72c27a89012c1eb03072007b8de42687df63049bb961cb64d799b0
---

## Purpose

@actor:guest buys the cart without creating an account, giving only an email address, and can still
follow the order afterwards through a signed link.

## Main flow

1. @actor:guest chooses "check out without an account" from the cart.
2. The system reserves the cart's stock for 15 minutes and opens the checkout.
3. @actor:guest enters an email address, with an optional box for marketing emails left unticked.
4. @actor:guest enters a shipping address (`specs/flow/enter-shipping-address.md`).
5. @actor:guest chooses a shipping option (`specs/flow/choose-shipping-option.md`).
6. @actor:guest pays with a new card; there are no saved cards to offer (`specs/flow/pay-by-card.md`).
7. @actor:guest places the order (`specs/flow/review-and-place-order.md`).
8. The system shows the order number and sends a confirmation email with a signed link to the order.

## Branches

- **[3] The email belongs to an existing account** → the page suggests logging in, but checkout continues without one if @actor:guest declines.
- **[3] The email is malformed** → the field is refused before the address step opens.
- **[6] The payment fails** → the order exists in `pending-payment`, and the confirmation page offers to pay again with another card.

## Edge cases

- The billing address defaults to the shipping address; a different one can be entered at step 6.
- An account created later with the same email, once verified, gets this order attached.

## Scenarios

### Scenario: Order placed without an account

- **GIVEN** @actor:guest with two items in the cart and no account
- **WHEN** they give an email, an address in a shipping country, a shipping option and a valid card, and place the order
- **THEN** the order is created, the card is authorised, and an email with a signed link to the order is sent to that address

### Scenario: Signed link is the only way back to the order

- **GIVEN** an order placed by @actor:guest
- **WHEN** someone enters its order number and email anywhere on the storefront
- **THEN** no order is shown, and only the signed link from the email opens it

### Scenario: Email of an existing account

- **GIVEN** an email that belongs to an account
- **WHEN** @actor:guest enters it and declines to log in
- **THEN** checkout continues and the order is not attached to the account until it is verified as theirs
