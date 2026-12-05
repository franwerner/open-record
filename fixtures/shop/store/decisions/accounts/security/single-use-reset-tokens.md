---
title: Password reset tokens are single-use
description: A reset link carries a random token, valid once and for one hour, stored only as a hash.
status: accepted
serves: [specs/flow/reset-password.md]
body-hash: f7ca1caa231c1256e8238bdacd20b3cdf67dc0e69557b52fea975937ae1ce229
---

## Context

A password reset link is a key to the account: whoever holds it can set a new password. Links end up
in places nobody controls: forwarded emails, mail archives, browser history, corporate link scanners
that open every URL. A database read by an attacker must not yield working links either. The link has
to be usable by a real @actor:customer who opens their mail a few minutes later.

## Decision

A reset link carries a **random token, valid once and for one hour, stored only as a hash**:

- The token is 32 bytes from the CSPRNG, base64url-encoded in the link's path. The database keeps its
  SHA-256 hash, the account id, the creation time and the time it was used.
- It is valid for 60 minutes from creation. Requesting a new link invalidates every earlier one for
  that account.
- Opening the link only shows the new-password form; the token is spent when the new password is
  saved, so a link scanner that opens it does not use it up.
- Saving a new password marks the token used, deletes every session of the account, clears a lock and
  the failed-login counter, and sends a "your password was changed" email.
- A reset does not bypass the second factor: the next login still asks for it.
- At most 3 reset emails are sent per account per hour; further requests get the same answer and no email.
- Used and expired tokens are deleted within 24 hours.

## Alternatives

- **A signed, self-contained token (HMAC of account id and expiry).** Rejected: it cannot be made
  single-use without storing it, and every unused link stays valid until it expires.
- **A 6-digit code by email.** Rejected: one million values are guessable within the hour without strict
  per-account attempt limits, and the code is typed rather than clicked.
- **A 24-hour validity.** Rejected: longer exposure of links in inboxes for no measurable gain; 94% of
  resets complete within 15 minutes of the request.

## Consequences

- An @actor:customer who opens the link after an hour must request a new one.
- A leaked database or mail archive holds no usable reset link.
- Opening the email on one device and resetting on another works, because the token is in the link.
