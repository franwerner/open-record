---
title: Logins are throttled and locked
description: Failed logins are throttled per account and per IP, and ten failures lock the account for 30 minutes.
status: accepted
serves: [specs/process/lock-account-after-failed-logins.md]
body-hash: 32e348bd8a83ef83cd6278853a28348d3531a773a87bedcbe53848fe0ff6094f
---

## Context

The login form is the first target of credential stuffing: lists of leaked email and password pairs
tried at a rate of thousands per minute, from many IP addresses. The gateway already limits requests
per IP (platform/security/rate-limits-at-the-gateway), but a slow attack on one account from rotating
addresses passes under it, and a fast attack from one address on many accounts is about logins, not
general traffic. A lock must not become a way for anyone to keep a real @actor:customer out of their
account indefinitely.

## Decision

Failed logins are counted **per account and per IP address**, in the accounts schema:

- A failure is a wrong password, or a wrong second-factor or recovery code after a correct password.
- Per account: from the 3rd consecutive failure, each further attempt is answered no sooner than
  2^(n−3) seconds after the previous one, capped at 30 seconds. The **10th consecutive failure locks
  the account for 30 minutes** (specs/process/lock-account-after-failed-logins.md).
- While locked, every login attempt is refused without checking the password, and the lock is not
  extended by those attempts.
- The lock ends after 30 minutes, or earlier when the owner completes a password reset. A successful
  login or the end of the lock resets the counter to zero.
- Per IP: more than 30 failed logins in 10 minutes, across any accounts, make that address get `429`
  on the login endpoint for the next 10 minutes. Successful logins do not count.
- Every failure emits a `LoginFailed` event with the account id and the consecutive count; the
  lock and the security email are handled from that event.
- The answer for a lock, a throttle and a wrong password differ only in message: `Too many attempts.
  Try again later or reset your password.` for the first two, never stating that the account exists.
- Staff accounts follow the same rules with their own counters.

## Alternatives

- **CAPTCHA after three failures.** Rejected: solving services make it cheap to bypass, and it adds
  friction for every @actor:customer who mistypes.
- **Lock until a reset, with no time limit.** Rejected: anyone who knows an email could keep that
  account locked forever.
- **IP limits only.** Rejected: a distributed attack on one account spreads under any per-IP limit.

## Consequences

- An attacker can lock a known account for 30 minutes at a time; the owner can still reset the password.
- Counting failures is one write per failed attempt.
- Large shared networks may hit the per-IP limit; the threshold is kept high enough that this has not
  been seen in testing.
