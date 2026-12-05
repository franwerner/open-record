---
title: Checkout errors have stable codes
description: Every checkout failure answers a stable machine-readable code the storefront maps to a message.
status: accepted
body-hash: 0797feb72c87c31c356bf514337259f5692a069573ac98779a752e67ffee38e7
---

## Context

The storefront, the mobile web view and merchants' integrations through the public API all show
checkout failures. Before this decision, failures returned English sentences that the storefront matched
by substring to pick a translation; rewording one message broke the French and German storefronts for
two days. Clients need something stable to branch on, and people need a message in their language.

## Decision

Every checkout failure answers a stable, machine-readable code, and the client maps the code to a
message.

- The body is `{"error": {"code": "<code>", "message": "<English text for logs>", "details": {...}}}`
  with the HTTP status that fits: 400 for malformed input, 409 for conflicts with current state, 422 for
  business refusals, 502 for an outside service failing.
- `details` carries what the message needs, for example the short lines and units left for
  `stock_unavailable`.
- The codes today: `address_invalid`, `country_not_shipped`, `line_not_shippable`,
  `shipping_option_expired`, `stock_unavailable`, `reservation_expired`, `cart_changed`,
  `email_unverified`, `payment_declined`, `payment_challenge_failed`, `payment_unavailable`,
  `idempotency_key_missing`, `idempotency_key_reused`.
- Codes are snake_case English and part of the public API's contract: within one major version a code is
  never renamed, removed or given another meaning (`decisions/platform/contracts/api-versioned-by-url.md`).
  New codes may be added, and clients must show a generic message for a code they do not know.
- The `message` text may change at any time and is never shown to @actor:customer as is.
- A payment decline carries the provider's reason only as a coarse category (`insufficient_funds`,
  `card_expired`, `do_not_honor`), never the raw provider text.

## Alternatives

- **Translated messages from the server.** Rejected: every client would depend on our copy and our
  languages.
- **HTTP status codes alone.** Rejected: `422` covers a dozen different situations.
- **Numeric codes.** Rejected: unreadable in logs and in client code.

## Consequences

- Wording and translations change without breaking any client.
- Adding a code is a documented API change; removing one waits for the next major version.
- Clients must keep a mapping table and a generic fallback message.
