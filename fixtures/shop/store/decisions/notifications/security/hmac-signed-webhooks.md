---
title: Webhooks are signed with HMAC
description: Every webhook carries an HMAC-SHA256 signature of its body and a timestamp, with a per-endpoint secret.
status: accepted
serves: [specs/process/deliver-webhooks.md, specs/flow/configure-a-webhook.md]
body-hash: 60a41c0b1508a2044767dc71d5095f9227c24a4f3a0690940c5f64e211e64e34
---

## Context

Webhook URLs are public: anyone who learns one can post forged events to it, such as a fake
`order.paid` that makes a receiver release goods. A captured genuine request can also be replayed
later. Receivers are built by @actor:merchant's own developers in many languages, so the
verification must be simple to implement with standard libraries.

## Decision

Every webhook request carries an HMAC-SHA256 signature of its body and a timestamp, computed with a
secret that belongs to the endpoint.

- The secret is 32 random bytes, generated when the endpoint is created and shown once, prefixed
  `whsec_`. It is stored encrypted with the platform's data encryption keys, never hashed, because
  the platform needs it to sign.
- The request carries `Shopfront-Signature: t=<unix seconds>,v1=<hex digest>`, where the digest is
  HMAC-SHA256 over the string `<t>.<raw body>`.
- Receivers are told to compare digests in constant time and to reject a `t` more than 5 minutes
  from their clock, which bounds replay.
- Rotating the secret issues a new one and keeps the old one valid for 24 hours; during that window
  the header carries two `v1=` values, one per secret.
- Each delivery also carries `Shopfront-Event-Id`, so a receiver can drop duplicates.

## Alternatives

- **Mutual TLS.** Rejected: most receivers sit behind hosting that cannot request client
  certificates.
- **A static token in a header.** Rejected: it does not bind the body, so a leaked token lets
  anyone forge any event, and it gives no replay protection.
- **Asymmetric signatures (Ed25519).** Rejected for now: stronger in that receivers hold no
  secret, but few receivers have a ready library, and HMAC-SHA256 is what they already know from
  other platforms.

## Consequences

- A receiver that verifies cannot be fooled by forged or replayed requests older than 5 minutes.
- A receiver that does not verify gains nothing; the documentation and the test console show a
  working verification in five languages.
- Secrets must be decryptable by the platform, so a database leak plus a key leak would expose
  them; key rotation (`specs/process/rotate-encryption-keys.md`) limits that window.
