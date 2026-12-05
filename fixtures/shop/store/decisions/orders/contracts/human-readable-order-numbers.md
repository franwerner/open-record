---
title: Order numbers are short and readable
description: Customers see a short sequential order number; internal ids are never shown.
status: accepted
serves: [specs/flow/view-order-history.md]
body-hash: 11ec0825747086b95e9e8a416ea0d0054aca45ceae9215ae95768dd92aef0d96
---

## Context

@actor:customer quotes the order number on the phone, in emails and on returned parcels. Internal ids
are UUIDs, 36 characters that nobody can read aloud, and exposing them also lets anyone see that two
orders belong to the same system and probe the API with them. Support tickets that quoted a UUID were
mistyped in about one case in ten.

## Decision

Every order gets an order number when it is placed: the prefix `SF-` and a number of at least seven
digits from a database sequence starting at 1000001, for example `SF-1004217`.

- The number is assigned in the same transaction that creates the order and never changes, even when
  the order is edited or cancelled.
- The sequence may leave gaps (a rolled-back transaction consumes a number); numbers are unique, not
  contiguous.
- @actor:customer, @actor:guest and @actor:support-agent see only the order number: in emails, on the
  order history (specs/flow/view-order-history.md), on invoices and on the packing slip. The back office
  searches by it.
- The public API addresses an order by its number, `/v1/orders/SF-1004217`, and access is checked
  against the requester, so knowing a number grants nothing. Internal UUIDs stay inside the platform and
  in events.
- Search accepts the number with or without the prefix and with spaces, and is case-insensitive.

## Alternatives

- **Random short codes such as `K7Q-4XP`.** Rejected: harder to read aloud than digits, and they still
  need a uniqueness check.
- **Expose the UUID.** Rejected: unreadable and error-prone over the phone.
- **Date-based numbers such as `20260412-0042`.** Rejected: longer, and they reveal daily volume just as
  plainly.

## Consequences

- Sequential numbers reveal the approximate number of orders placed; this is accepted.
- The sequence is one more piece of state to keep across database restores.
- Every lookup by number goes through an index on `order_number`.
