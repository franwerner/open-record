---
title: Passwords are hashed with Argon2id
description: Passwords are stored as Argon2id hashes with per-user salts.
status: accepted
serves: [specs/flow/sign-up.md, specs/rule/password-policy.md]
body-hash: 456172cd3c66b2aa67206239f0adbb84a992a276aa876a841345005947553562
---

## Context

Every storefront and staff account authenticates with a password, and the accounts schema is the most
valuable thing in the database to an attacker: a dump of it must not turn into working logins. The
hash has to be slow enough to make offline guessing expensive, but a login is on the critical path of
checkout for returning buyers, and the application servers have 4 vCPUs and 8 GiB of memory each. A
peak of about 40 logins per second across the fleet has to be absorbed without queueing.

## Decision

Passwords are hashed with **Argon2id** and stored as a PHC string in `password_hash`, in the
`customers` and `staff_members` tables alike:

- Parameters: memory 64 MiB, 3 iterations, parallelism 1, a 16-byte salt from the operating system's
  CSPRNG generated per hash, a 32-byte output. One hash takes about 250 ms on a production instance.
- The parameters are part of the stored string, so they can be raised without a migration: when a
  login succeeds and the stored parameters are weaker than the current ones, the password is rehashed
  in the same request.
- Each instance hashes at most 8 passwords at once; a ninth request waits up to 2 seconds for a slot,
  then answers `503` with `Retry-After: 2`. This caps memory at 512 MiB per instance.
- An unknown email is answered after hashing the password against a fixed dummy hash, so the response
  time does not tell whether the account exists.
- The plain password exists only in the request's memory: it is never logged
  (platform/observability/redact-personal-data-in-logs), never stored, never sent to another service.
- No pepper: a key held outside the database would have to be rotated with every hash re-derived,
  which cannot be done without the passwords.

The accounts component owns hashing and verification; no other component sees a password or its hash.

## Alternatives

- **bcrypt at cost 12.** Rejected: it is not memory-hard, so GPU guessing is far cheaper than against
  Argon2id, and it silently truncates passwords at 72 bytes while the policy allows up to 128 characters.
- **scrypt.** Rejected: comparable strength, but its parameters are harder to tune and the libraries in
  the stack expose Argon2id as the maintained default.
- **PBKDF2-SHA256 at 600,000 iterations.** Rejected: CPU-hard only, and the iteration count needed to
  match Argon2id would cost more CPU per login.

## Consequences

- Each login costs about 250 ms of CPU and 64 MiB of memory; a burst above the concurrency limit gets
  a `503` instead of exhausting the instance.
- Raising the parameters takes effect gradually, as each account logs in; dormant accounts keep the
  old parameters until their next login.
- Load tests must include login traffic, because it is the most memory-hungry request the storefront
  serves.
