---
title: Personal data is exported as JSON
description: A data export is one JSON file with a documented schema, delivered by a link that expires in 24 hours.
status: accepted
serves: [specs/flow/export-my-data.md]
body-hash: e0d35668a3a1ddd80e7a6624a2b0fed51c39fe705bdf003d4ac3e0275b6d6012
---

## Context

Data protection law gives every @actor:customer the right to a copy of their personal data, in a
structured, commonly used and machine-readable format, within one month. The data is spread across
components: profile and addresses in accounts, orders and returns in orders, store credit in payments,
preferences and sent messages in notifications. Requests used to be answered by hand by
@actor:support-agent, about 15 per month, each taking around an hour.

## Decision

A data export is **one JSON file with a documented schema**, built by a background job and delivered
by a link that **expires 24 hours** after it is issued:

- The file is UTF-8 JSON, named `shopfront-export-<date>.json`, with a top-level `schema` field set to
  `shopfront.personal-data-export/v1` and `generated_at` in UTC.
- Top-level sections: `profile`, `addresses`, `orders` (with lines, amounts in minor units and their
  currency, and shipments), `returns`, `store_credit`, `saved_cards` (brand, last four digits and
  expiry only), `notification_preferences`, `messages` (the notification log, 90 days), `sessions` and
  `login_history` (90 days).
- The schema is documented next to the public API. Version 1 only gains optional fields; removing or
  renaming a field means `v2`.
- Each component provides its section through its public interface; accounts assembles the file and
  never reads another component's tables.
- The file is written encrypted to object storage. The link is signed, works only for the logged-in
  account that asked, and the file is deleted when the link expires.
- One export can be in progress per account, and at most 3 can be requested in 7 days.

## Alternatives

- **A ZIP of CSV files, one per table.** Rejected: nested data such as order lines becomes several files
  joined by ids, and CSV carries no types.
- **A rendered PDF.** Rejected: readable, but not machine-readable as the law requires.
- **Emailing the file.** Rejected: personal data would sit in mail servers and inboxes without expiry.

## Consequences

- Each component that adds personal data must add it to its section of the export, or the export is
  incomplete.
- Requests take minutes instead of a working hour of support time.
- The file is large for an @actor:customer with many orders; the job streams it instead of building it
  in memory.
