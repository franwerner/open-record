---
title: Reset a password
description: A customer who forgot their password sets a new one through an emailed link.
status: accepted
components: [accounts, notifications]
initiated-by: [customer]
body-hash: 62fa02c509de5ca4a30adbf053a25d048291616c8c635ccdc5a64c53ea37115a
---

## Purpose

A @actor:customer who forgot their password sets a new one through a single-use link sent to their
email, without telling anyone else whether the account exists.

## Main flow

1. The @actor:customer follows "Forgot your password?" and enters their email.
2. The storefront shows "If an account exists for this email, we sent a link to reset the password."
3. The platform creates a reset token valid for 60 minutes, invalidates any earlier one, and queues the
   reset email (decisions/accounts/security/single-use-reset-tokens.md).
4. The notifications component sends the email with the link, even if the @actor:customer opted out of
   marketing.
5. The @actor:customer opens the link and the storefront shows the new-password form.
6. The @actor:customer enters a new password that meets specs/rule/password-policy.md.
7. The platform saves the new hash, marks the token used, deletes every session of the account, clears
   a lock and resets the failed-login counter.
8. The platform queues a "your password was changed" email and the storefront sends the
   @actor:customer to the login form.

## Branches

- **[3] No account has this email** → nothing is created or sent; the screen is the same as in step 2.
- **[3] Three reset emails were already sent for this account in the last hour** → no email is sent;
  the screen is the same as in step 2.
- **[5] The token is expired, used or replaced** → the page says "This link is no longer valid" and
  offers to send a new one.
- **[6] The password is refused by the policy** → the form shows the reason and the token stays valid.

## Edge cases

- An `unverified` account becomes `active` when the reset completes, because the link proves the email.
- A `locked` account is unlocked by the reset; the lock does not run its 30 minutes.
- Two-factor authentication stays on: the next login still asks for a code.
- An account in `pending_deletion` can reset its password; the next login shows the deletion date and
  the "Keep my account" button.

## Scenarios

### Scenario: password reset with a fresh link

- **GIVEN** an `active` account logged in on two devices
- **WHEN** the @actor:customer resets the password through a link opened 10 minutes after the request
- **THEN** the new password works, both sessions are ended, and a "password changed" email is sent

### Scenario: link used twice

- **GIVEN** a reset link already used to set a new password
- **WHEN** the link is opened again
- **THEN** the page says the link is no longer valid and the password is unchanged

### Scenario: unknown email

- **GIVEN** no account with the email `nobody@example.com`
- **WHEN** a reset is requested for it
- **THEN** the screen is the same as for a known email and no email is sent
