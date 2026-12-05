---
title: Enable two-factor authentication
description: A customer turns on a time-based one-time password for their login.
status: accepted
components: [accounts]
initiated-by: [customer]
body-hash: 133560850cb2434904bb4913f06a64f80e478f6d0d26e5647068cd403348ff57
---

## Purpose

A @actor:customer adds a time-based one-time password to their login, so a stolen password alone no
longer opens the account (decisions/accounts/security/totp-second-factor.md).

## Main flow

1. The @actor:customer opens Security in their account settings and chooses "Turn on two-factor
   authentication".
2. The storefront asks for the current password and the platform verifies it.
3. The platform generates a 160-bit secret and the storefront shows it as a QR code and as base32 text.
4. The @actor:customer scans it with an authenticator app and enters the 6-digit code the app shows.
5. The platform verifies the code within one 30-second step of its clock and stores the secret
   encrypted.
6. The storefront shows 10 recovery codes once, with buttons to copy and download them.
7. The @actor:customer confirms they saved the codes, and two-factor authentication is on.
8. The platform replaces the current session id and queues a security email "Two-factor authentication
   was turned on".

## Branches

- **[2] The password is wrong** → the setup does not start, and the failure counts towards the lock.
- **[5] The code is wrong** → the storefront shows "That code did not match" and the same secret can be
  tried again; after 5 wrong codes the setup is cancelled and must start from step 1.

## Edge cases

- The setup expires 10 minutes after step 3; the secret is discarded and nothing is enabled.
- Turning it on again while already on is not offered; the settings show "Generate new recovery codes"
  instead, which invalidates the old set.
- Turning it off requires the password and a valid code or recovery code, and sends a security email.

## Errors facing the actor

- Clock drift on the phone larger than 30 seconds: "That code did not match. Check that your phone's
  time is set automatically."

## Scenarios

### Scenario: two-factor turned on

- **GIVEN** an `active` account without two-factor authentication
- **WHEN** the @actor:customer enters the password, scans the code, enters a valid code and confirms the recovery codes
- **THEN** the next login asks for a TOTP code and a security email was queued

### Scenario: setup abandoned

- **GIVEN** a setup started at step 3
- **WHEN** 10 minutes pass without a valid code
- **THEN** two-factor authentication stays off and the secret is not stored

### Scenario: wrong first code

- **GIVEN** a setup showing its QR code
- **WHEN** the @actor:customer enters a code from another account in the app
- **THEN** the setup is not completed and the screen asks for the code again
