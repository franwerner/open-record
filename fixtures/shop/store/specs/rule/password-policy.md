---
title: Password policy
description: What a password must be, and which passwords are refused.
status: accepted
components: [accounts]
body-hash: e6d956d5b175aabfdaa10d5bb76c27663193f7f3688a0b5bfe739bdb4ff6558a
---

## Purpose

Decide which passwords an account may have, for @actor:customer and staff accounts alike, favouring
length and refusing known-breached passwords over composition rules.

## Rule

- Length: at least 12 and at most 128 characters, counted after Unicode NFKC normalisation. Any
  character is allowed, spaces included; leading and trailing spaces are kept.
- No composition rules: no required digits, capitals or symbols.
- Refused if it appears in the breached-password list: the 1,000,000 most common passwords from public
  breach corpora, shipped with the service and checked locally, case-insensitively. The password never
  leaves the server.
- Refused if it contains the account's email address or the part before the `@`, case-insensitively.
- Refused if it is a single character repeated, or a run of 12 or more consecutive keyboard or
  alphabet characters such as `qwertyuiopas` or `abcdefghijkl`.
- Refused if it equals the account's current password, when changing or resetting it.
- No expiry: a password is never forced to change on a schedule, only after a suspected compromise.
- The same rule applies at sign-up, password change, password reset and staff invitation acceptance.
- The storefront shows a strength meter, but only this rule decides whether a password is accepted.

Each refusal names its reason: `password_too_short`, `password_too_long`, `password_breached`,
`password_contains_email`, `password_too_simple`, `password_unchanged`.

## Scenarios

### Scenario: long passphrase accepted

- **GIVEN** an account with email `ana@example.com`
- **WHEN** the password `correct horse battery staple` is set
- **THEN** it is accepted with no composition requirement

### Scenario: breached password refused

- **GIVEN** a sign-up form
- **WHEN** the password `password1234` is submitted
- **THEN** it is refused with `password_breached` and no account is created

### Scenario: too short

- **GIVEN** a password reset form
- **WHEN** an 11-character password is submitted
- **THEN** it is refused with `password_too_short` and the reset token stays valid

### Scenario: contains the email

- **GIVEN** an account with email `marco.rossi@example.com`
- **WHEN** the password `marco.rossi-2026!` is set
- **THEN** it is refused with `password_contains_email`
