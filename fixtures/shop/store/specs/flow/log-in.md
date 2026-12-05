---
title: Log in
description: A customer logs in with email and password, and a second factor when enabled.
status: accepted
components: [accounts]
initiated-by: [customer]
body-hash: 6f412098fdf4d400e5f186c5fa4f843e4c24cc08860e71b42cdfca5bb696aff5
---

## Purpose

A @actor:customer proves who they are with email and password, plus a TOTP code when two-factor
authentication is on, and gets a server-side session on the storefront.

## Main flow

1. The @actor:customer enters their email and password on the login form.
2. The platform checks the account is not locked and the per-IP limit is not reached
   (decisions/accounts/security/login-throttling.md).
3. The platform verifies the password against the stored Argon2id hash, and rehashes it if its
   parameters are out of date.
4. If two-factor authentication is on, the storefront asks for the 6-digit code and the
   @actor:customer enters it within 5 minutes.
5. The platform creates a new session, sets the `sf_session` cookie and resets the failed-login counter
   (decisions/accounts/security/server-side-sessions.md).
6. The platform merges the cart built before login into the account's cart.
7. The storefront returns the @actor:customer to the page they came from.

## Branches

- **[3] The password is wrong** → the failure is counted, a `LoginFailed` event is emitted, and the form
  shows "Email or password is incorrect".
- **[4] The @actor:customer chooses "Use a recovery code"** → a valid unused recovery code is accepted
  once in place of the TOTP code, and the storefront warns how many codes are left.
- **[4] The code is wrong or already used** → the failure is counted like a wrong password and the code
  can be entered again.
- **[5] The account is in `pending_deletion`** → instead of the storefront, a page shows the deletion
  date and a "Keep my account" button (specs/flow/delete-my-account.md).

## Edge cases

- An unknown email is answered with the same message and after the same delay as a wrong password.
- An `unverified` account logs in normally and is reminded to verify its email.
- The 5 minutes for the second factor run out: the @actor:customer starts again from step 1.

## Errors facing the actor

- Locked or throttled: "Too many attempts. Try again later or reset your password."
- Hashing capacity exhausted: "We could not log you in right now. Try again in a moment." (`503`).

## Scenarios

### Scenario: login with second factor

- **GIVEN** an `active` account with two-factor authentication on
- **WHEN** the @actor:customer enters the right password and a valid TOTP code
- **THEN** a new session cookie is set and the failed-login counter is zero

### Scenario: wrong password

- **GIVEN** an `active` account with 4 consecutive failed logins
- **WHEN** the @actor:customer enters a wrong password
- **THEN** the counter is 5, a `LoginFailed` event is emitted, and no session is created

### Scenario: locked account refuses the right password

- **GIVEN** an account locked 10 minutes ago
- **WHEN** the @actor:customer enters the right password
- **THEN** the login is refused with "Too many attempts" and the lock still ends 30 minutes after it started
