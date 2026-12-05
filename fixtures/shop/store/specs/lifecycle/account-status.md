---
title: Account status
description: The states of an account from unverified to active, locked, pending deletion and deleted.
status: accepted
components: [accounts]
body-hash: bf2b6f38cf3a8612146da5beaa0f25a9bf75e5b490f2982e5dd4abca7afd49f1
---

## Purpose

The statuses a storefront account goes through, from sign-up to anonymisation, and what moves it
between them. Staff accounts have their own statuses and are not covered here.

## States and transitions

- unverified → active (the @actor:customer opens the verification link, or completes a password reset)
- unverified → locked (ten consecutive failed logins)
- unverified → pending_deletion (the @actor:customer confirms deletion)
- active → locked (ten consecutive failed logins)
- active → pending_deletion (the @actor:customer confirms deletion)
- locked → active (30 minutes pass, or a password reset completes, on an account with a verified email)
- locked → unverified (30 minutes pass on an account that never verified its email)
- pending_deletion → active (the @actor:customer chooses "Keep my account" within 30 days, with a verified email)
- pending_deletion → unverified (the @actor:customer chooses "Keep my account" within 30 days, without a verified email)
- pending_deletion → deleted (the @actor:scheduler runs the purge 30 days after the request)

## Scenarios

### Scenario: verification activates the account

- **GIVEN** an `unverified` account created 2 hours ago
- **WHEN** the @actor:customer opens the verification link
- **THEN** the account is `active` and can place orders

### Scenario: lock returns to the previous status

- **GIVEN** an `active` account locked 30 minutes ago
- **WHEN** the lock ends
- **THEN** the account is `active` again, not `unverified`

### Scenario: cancelled deletion

- **GIVEN** an `active` account moved to `pending_deletion` 5 days ago
- **WHEN** the @actor:customer chooses "Keep my account"
- **THEN** the account is `active` and its deletion date is cleared

### Scenario: deleted is final

- **GIVEN** an account in `deleted`
- **WHEN** anyone tries to log in with its former email and password
- **THEN** the login fails as for an unknown email and the account stays `deleted`
