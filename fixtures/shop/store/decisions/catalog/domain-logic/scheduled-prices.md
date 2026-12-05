---
title: Price changes can be scheduled
description: A price change carries an effective time; a job switches it on, so the merchant need not be online.
status: accepted
serves: [specs/flow/edit-a-product-price.md, specs/process/apply-scheduled-price-changes.md]
body-hash: 0cafa78391a10b7803f8233a074b82e496ad0be6e4f13a1fa486b7a682e71bcb
---

## Context

@actor:merchant plans price changes ahead: a sale starting Friday at 00:00 in the store's time zone, a
price increase on the first of the month. Before this decision, someone had to log in at midnight and
edit 200 variants by hand, and a sale that should have ended stayed live over a weekend twice in one
year. Price changes also have to reach the storefront read model, the search index and the CDN like any
other price edit.

## Decision

A price change carries an effective time; a job switches it on, so no one needs to be online.

- A variant's price per currency is a list of price rows, each with an amount in minor units and an
  `effective_from` timestamp in UTC; the current price is the row with the latest `effective_from` not
  in the future.
- A change with no effective time takes effect immediately; a scheduled change must be at least 5
  minutes and at most 365 days in the future.
- A sale is two scheduled changes: the sale price from its start, and the regular price from its end.
  The back office offers both in one form.
- @actor:scheduler starts `specs/process/apply-scheduled-price-changes.md` every minute; it switches on
  every change whose time has come and emits `variant.price_changed` for each.
- A pending scheduled change can be edited or cancelled until it takes effect; a past change cannot.
- Prices are never changed retroactively: an order keeps the price it was placed at.

## Alternatives

- **Change prices only by hand, live.** Rejected: needs staff online at the exact time and failed in
  practice.
- **A sale entity with start and end that overrides the price.** Rejected: two sources for the price of
  a variant, and every reader (cart, read model, search) would need to evaluate the override.
- **Evaluating effective times on every read.** Rejected: the read model, search index and CDN would not
  know when to refresh.

## Consequences

- Price changes take effect within one minute of their time, not to the second.
- The price history of a variant is kept, which also answers "what did this cost last March".
- A missed job run is caught up on the next run, since every due change is applied, not only those of
  the last minute.
