---
title: Sign up
description: A guest creates an account with an email and a password, and verifies the email.
status: accepted
components: [accounts]
initiated-by: [guest]
body-hash: ac289b5f7ee94973181d9a54f8fea6d18d2b7919c056344761fbd1107b72da8d
---

## Purpose

A @actor:guest creates an account with an email and a password, so later orders, addresses and
history are kept together once the email is verified.

## Main flow

1. The @actor:guest opens the sign-up form and enters an email, a password and their name, and
   accepts the terms; the marketing consent box is unchecked by default.
2. The storefront checks the password against specs/rule/password-policy.md and shows what is wrong
   before submitting.
3. The platform normalises the email (trimmed, lower-cased) and creates the account in `unverified`,
   with the password hashed as decisions/accounts/security/argon2-passwords.md says.
4. The platform logs the new account in and merges the cart built before sign-up into it.
5. The platform queues a verification email with a link valid for 48 hours.
6. The storefront shows "Check your inbox to verify your email" with a button to resend the link.
7. The new @actor:customer opens the link; the account becomes `active`.
8. The platform attaches every order placed as a @actor:guest with that email to the account and shows them in
   the order history.

## Branches

- **[3] The email already belongs to an account** → no account is created; the screen shows the same
  "Check your inbox" message, and the existing owner receives an email saying someone tried to sign up
  with their address, with a link to reset the password.
- **[7] The link is older than 48 hours or was replaced by a newer one** → the page says the link has
  expired and offers to send a new one.

## Edge cases

- At most 3 verification emails are sent per account per hour; a fourth request shows when the next
  one can be sent.
- An unverified account can browse, fill a cart and save addresses, but checkout answers
  `email_unverified` (decisions/accounts/security/verified-email-required.md).
- An email in `pending_deletion` or not yet anonymised counts as taken.

## Errors facing the actor

- A password refused by the policy: the field shows the reason, such as "At least 12 characters".
- An email that is not a valid address: "Enter a valid email address".

## Scenarios

### Scenario: verified sign-up

- **GIVEN** a @actor:guest with an email no account uses
- **WHEN** they sign up and open the verification link within 48 hours
- **THEN** the account is `active` and can place an order

### Scenario: email already registered

- **GIVEN** an account with the email `ana@example.com`
- **WHEN** a @actor:guest signs up with `ana@example.com`
- **THEN** no second account is created, the screen is the same as for a new email, and the owner receives a warning email

### Scenario: earlier orders attached on verification

- **GIVEN** two orders placed as a @actor:guest with `li@example.com`
- **WHEN** an account with that email is verified
- **THEN** both orders appear in that account's order history
