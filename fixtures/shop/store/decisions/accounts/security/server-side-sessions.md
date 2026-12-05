---
title: Sessions are server-side
description: A session is a random id in an HTTP-only cookie pointing at a server-side record, never a self-contained token.
status: accepted
serves: [specs/flow/log-in.md]
body-hash: d740c2f3d0fd9d573409b1d8d68c1dfdd32455455ee3636025a3e6a740b97138
---

## Context

A logged-in @actor:customer stays logged in for weeks on the storefront, and a staff member works in
the back office for a shift. Both need to be logged out at once when their password changes, their
account is locked or deleted, or a staff role is removed. A self-contained token, such as a signed JWT,
stays valid until it expires whatever happens to the account; making it revocable means a deny list
checked on every request, which is a server-side lookup anyway.

## Decision

A session is a **random id in a cookie pointing at a server-side record**:

- The id is 32 bytes from the CSPRNG, base64url-encoded. The database keeps only its SHA-256 hash, so a
  read of the sessions table cannot be replayed as a cookie.
- Records live in PostgreSQL, in the accounts schema: `customer_sessions` and `staff_sessions`, each
  with account id, created at, last seen at, expires at, IP address and user agent. `last_seen_at` is
  written at most once every 5 minutes per session.
- Storefront cookie `sf_session`; staff cookie `sf_staff_session`, scoped to the back-office host. Both
  are `HttpOnly`, `Secure`, `SameSite=Lax`, `Path=/`.
- Storefront sessions end after 14 days without a request, and 30 days after login at the latest. Staff
  sessions end after 30 minutes without a request, and 12 hours after login at the latest.
- The id is replaced at login and again when the second factor is verified, so an id planted before
  login is worthless after it.
- Changing or resetting the password, locking the account, requesting deletion, and removing a staff
  member or changing their role delete the account's other sessions in the same transaction.
- The session record also holds the CSRF token (decisions/accounts/security/csrf-protection.md).
- Expired records are deleted by a daily job within 24 hours of their expiry.

## Alternatives

- **Signed JWT in a cookie.** Rejected: it cannot be revoked before it expires without a deny list,
  and it carries account data to the browser.
- **Sessions in Redis.** Rejected: Redis holds only what can be lost
  (platform/runtime/redis-for-caching); losing it would log everyone out and lose the record of which
  sessions were revoked.
- **Short-lived access token with a refresh token.** Rejected: two tokens and a refresh endpoint for a
  first-party web storefront, with revocation still delayed by the access token's lifetime.

## Consequences

- Every authenticated request reads one row by primary key; this is the cost of instant revocation.
- @actor:customer and staff can list their active sessions and end any of them from their settings.
- The public API does not use sessions; it authenticates with API keys
  (platform/security/hashed-api-keys).
