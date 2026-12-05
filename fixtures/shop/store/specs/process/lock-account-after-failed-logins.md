---
title: Lock an account after failed logins
description: Repeated failed logins lock the account for a while and tell its owner.
status: accepted
components: [accounts, notifications]
initiated-by: [event-bus]
body-hash: 4afc34486b9a664059ba8278a066a3c2c171756e79c2724ba4111807b20d5d94
---

## Purpose

Stop a password from being guessed on one account by locking it for 30 minutes after ten consecutive
failed logins, and tell its owner (decisions/accounts/security/login-throttling.md).

## Trigger

The @actor:event-bus delivers a `LoginFailed` event, emitted through the outbox by every failed
password, TOTP or recovery-code check, carrying the account id, whether it is a storefront or a staff account, and
the consecutive failure count.

## Main flow

1. The accounts consumer receives the `LoginFailed` event and ignores it if its event id was already
   processed.
2. The consumer reads the account and checks the count is 10 or more and the account is not already
   locked.
3. The consumer sets the status to `locked` with `locked_until` 30 minutes after the failure's time and
   deletes the account's sessions, in one transaction that also writes an `AccountLocked` event.
4. The @actor:event-bus delivers `AccountLocked` to notifications.
5. Notifications sends the owner a security email: the time of the lock, the number of attempts, when
   it ends, and a link to reset the password. It is sent whatever the marketing preferences.
6. When `locked_until` passes, the next login attempt finds the lock over, sets the status back to what
   it was before the lock and resets the counter.

## Edge cases

- The login endpoint itself refuses any attempt once the counter reaches 10, so attempts arriving before
  this process runs are refused too.
- An event for an account already `locked` changes nothing and sends no second email.
- Completing a password reset ends the lock at once and resets the counter.
- An event that arrives more than 30 minutes after the failure locks nothing, because the lock would
  already be over.
- An account in `pending_deletion` is not locked; its failures are only counted.
- More than 5 accounts locked in one minute raise an alert for a possible credential-stuffing attack.

## Scenarios

### Scenario: tenth failure locks the account

- **GIVEN** an `active` account with 9 consecutive failed logins
- **WHEN** the @actor:event-bus delivers `LoginFailed` with count 10
- **THEN** the account is `locked` until 30 minutes after the failure, its sessions are gone, and one security email is sent

### Scenario: duplicate event

- **GIVEN** an account locked by the event with id `evt-81`
- **WHEN** the @actor:event-bus delivers `evt-81` again
- **THEN** nothing changes and no second email is sent

### Scenario: lock runs out

- **GIVEN** an account locked 31 minutes ago
- **WHEN** the owner logs in with the right password
- **THEN** the login succeeds, the account is `active` and the counter is zero
