---
title: Returns are accepted for 30 days
description: Items can be returned within 30 days of delivery, except for categories marked final sale.
status: accepted
serves: [specs/flow/request-a-return.md, specs/rule/return-window.md]
body-hash: 4a3c11f7cb57d5cbf3fd09cac57cfe8875f1829029969d6974dd732e274a2db8
---

## Context

Consumer law in the store's markets gives at least 14 days to withdraw from a distance purchase, and
competitors offer 30. Returns cost a shipping label, handling and sometimes a write-off, so the window
must be long enough to sell with and short enough to close the books: an order is closed once nothing
can come back (specs/process/close-delivered-orders.md). Some goods, such as underwear, cut fabric and
personalised items, cannot be resold once sent and are excluded by law or by store policy.

## Decision

Items can be returned within 30 days after delivery, counted in calendar days from the delivery date
reported for the shipment that held them, up to 23:59 in the store's time zone on day 30.

- A category can be marked `final_sale` by @actor:merchant; its products cannot be returned, and the
  product page and order page say so. The flag is copied onto the order line when the order is placed,
  so a later change to the category does not affect past orders.
- @actor:customer requests a return per line and quantity, with a reason from a fixed list
  (`wrong_size`, `damaged`, `not_as_described`, `changed_mind`, `other`).
- @actor:support-agent approves or rejects each request (specs/flow/approve-a-return.md). The refund is
  made against the original capture when the items arrive, never before.
- Return shipping is free for `damaged` and `not_as_described`; for other reasons its cost, a flat
  amount set per country, is deducted from the refund.
- Only @actor:support-agent can accept a return after the window, recording an override reason.

## Alternatives

- **14 days, the legal minimum.** Rejected: below what competitors offer, and a frequent complaint.
- **60 days.** Rejected: orders would stay open twice as long and seasonal items would come back
  unsellable.
- **Count from the order date.** Rejected: slow deliveries would eat the window unfairly.

## Consequences

- Orders stay open for 30 days after their last delivery before they can be closed.
- Final-sale items need the flag set before they are sold; setting it later protects only new orders.
- Split shipments give the lines of one order different return deadlines.
