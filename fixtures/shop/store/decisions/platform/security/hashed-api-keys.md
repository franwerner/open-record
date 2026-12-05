---
title: API keys are stored hashed
description: API keys are shown once at creation and stored only as hashes, with a visible prefix to tell them apart.
status: accepted
serves: [specs/flow/rotate-an-api-key.md]
body-hash: 78569ec057e7f49e422d9eefd10a7fe4f684ca7254df480c75ac9829197950d4
---

## Context

API keys let @actor:merchant's own systems, and the warehouse scanners, call the public API. A
key is as powerful as a staff login and never expires on its own. If keys were stored in plain
text, anyone who read the database, a backup or a log would hold working credentials for every
integration. @actor:merchant also needs to tell keys apart in the back office, and to know which
one an integration uses, without seeing the secret.

## Decision

API keys are shown once at creation and stored only as hashes, with a visible prefix to tell them
apart.

- A key is `sf_live_` followed by 40 random base62 characters (about 238 bits of entropy). Its
  first 8 random characters form the public prefix, shown in the back office and in request logs.
- The database stores the prefix, the SHA-256 hash of the whole key, its name, its scopes, its
  creator, `created_at`, `last_used_at` and `expires_at` if one is set. A plain fast hash is enough
  because the key is long and random; a slow password hash would add latency to every request.
- The full key is shown once, in the creation response; it cannot be retrieved later, only
  replaced (`specs/flow/rotate-an-api-key.md`).
- The gateway looks a key up by its prefix and compares hashes in constant time; the result is
  cached in Redis for 60 seconds, and revoking a key clears that cache entry.
- A store may have at most 20 active keys; each carries scopes such as `orders:read` or
  `inventory:write`, and the gateway refuses calls outside them with `403`.
- Keys found in a public code repository by the hosting provider's secret scanning are revoked
  automatically and @actor:merchant is emailed.

## Alternatives

- **Store keys encrypted.** Rejected: whoever gets the encryption key gets every API key; nothing
  needs the plain key back.
- **Short-lived OAuth tokens only.** Rejected: warehouse scanners and simple integrations cannot
  run an OAuth flow; OAuth may be added later next to keys.
- **Hash with bcrypt.** Rejected: about 100 ms per request for no gain against random keys.

## Consequences

- A lost key cannot be recovered, only rotated.
- A database or backup leak exposes no usable key.
- Support can identify a key from a log line by its prefix, without ever seeing a secret.
