---
title: Check out as a customer
description: A logged-in customer places an order with saved addresses and payment methods.
status: accepted
components: [checkout]
initiated-by: [customer]
body-hash: 7057829602befdd923384b4f03dd1138f6be3cd421e32f1936a1d944f35de338
---

## Purpose

@actor:customer, logged in, places an order using the addresses and cards saved on their account, with
fewer fields to fill than without an account.

## Main flow

1. @actor:customer chooses "checkout" from the cart while logged in.
2. The system checks the account's email is verified.
3. The system reserves the cart's stock for 15 minutes and opens the checkout.
4. The system preselects the default shipping address; @actor:customer keeps it, picks another saved one or enters a new one (`specs/flow/enter-shipping-address.md`).
5. @actor:customer chooses a shipping option (`specs/flow/choose-shipping-option.md`).
6. The system preselects the default saved card; @actor:customer keeps it, picks another or enters a new card (`specs/flow/pay-with-saved-card.md`, `specs/flow/pay-by-card.md`).
7. @actor:customer chooses whether to apply their store credit balance in the order's currency.
8. @actor:customer places the order (`specs/flow/review-and-place-order.md`).
9. The system shows the order number, adds the order to the account's order history and sends the confirmation email.

## Branches

- **[2] The email is not verified** → checkout is refused with `email_unverified` and a button to resend the verification email.
- **[4] No saved address** → the address form opens empty.
- **[6] A saved card has expired** → it is shown greyed out and cannot be chosen.
- **[7] Store credit covers the whole total** → no card is needed and step 6 is skipped on placing.

## Scenarios

### Scenario: Checkout with saved address and card

- **GIVEN** @actor:customer with a verified email, a default address and a default saved card
- **WHEN** they open checkout, choose a shipping option and place the order
- **THEN** the order is placed with the default address copied onto it and the saved card authorised

### Scenario: Unverified email cannot place an order

- **GIVEN** @actor:customer whose email is not verified
- **WHEN** they open checkout
- **THEN** checkout answers `email_unverified` and no stock is reserved

### Scenario: Store credit applied

- **GIVEN** @actor:customer with 20.00 EUR of store credit and a cart of 65.00 EUR
- **WHEN** they apply the credit and place the order
- **THEN** 20.00 EUR is spent from the ledger and 45.00 EUR is authorised on the card
