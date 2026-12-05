---
title: The second factor is TOTP
description: Two-factor authentication uses time-based one-time passwords with single-use recovery codes; no SMS codes.
status: accepted
serves: [specs/flow/enable-two-factor.md, specs/flow/log-in.md]
body-hash: 13e41ad192ddb522b29cfc8df3e36ae0b03afd6fdd0fb667d3cfab22449e0c5c
---

## Context

A password alone is the most common way into an account: reused passwords leak from other sites, and a
taken-over account exposes addresses, order history, saved cards and store credit. Staff accounts can
refund money and change prices, so they need a second factor without exception; @actor:customer
accounts should be able to opt in. SMS codes cost about 0.05 EUR each, arrive late or not at all in
some of the countries the store ships to, and can be intercepted through SIM swapping.

## Decision

The second factor is a **time-based one-time password** (RFC 6238), with recovery codes as the only
fallback:

- Algorithm SHA-1, 6 digits, 30-second step, accepted within one step either side of the server clock.
- The shared secret is 160 random bits, shown once as a QR code (`otpauth://` URI) and as base32 text.
  It is stored encrypted with the application data key (platform/security/secrets-in-a-vault), never
  in plain text.
- A code is accepted once: the last accepted time step is stored, and a code from that step or an
  earlier one is refused.
- Enabling it issues 10 recovery codes of 10 characters each, shown once and stored as Argon2id hashes.
  Each one works once; generating a new set invalidates the old one.
- Turning it off needs the password and a current code or a recovery code, and sends a security email.
- It is optional for @actor:customer accounts and mandatory for every staff account: a staff member
  cannot use the back office until it is enabled.
- A wrong code counts as a failed login (decisions/accounts/security/login-throttling.md).

## Alternatives

- **SMS codes.** Rejected: per-message cost, unreliable delivery abroad, and SIM-swap takeover. SMS is
  kept for shipping updates only (notifications/integration/sms-is-optional).
- **Email codes.** Rejected: the email inbox is also how a password is reset, so it would not be a
  second, independent factor.
- **WebAuthn passkeys only.** Rejected for now: support differs between the browsers and devices the
  storefront serves, and recovery when the only device is lost needs its own design. It can be added
  later next to TOTP.

## Consequences

- An @actor:customer who loses both the device and the recovery codes cannot log in without
  @actor:support-agent verifying their identity by hand, which takes up to two working days.
- No message costs and no delivery dependency at login.
- Staff onboarding includes installing an authenticator app.
