---
title: No backorders
description: A variant with no available stock cannot be bought; the storefront shows it as out of stock.
status: accepted
serves: [specs/rule/no-overselling.md]
body-hash: c239456439cf566b36bde29a605a392aefda07f5cbfe863c881b2278de28ff8a
---

## Context

Some stores sell items they do not have and ship them when stock arrives. @actor:merchant buys
from suppliers with lead times of two to eight weeks, with no confirmed delivery dates in the system.
A backorder would capture no money until shipment
(decisions/payments/domain-logic/authorise-then-capture.md), but a card authorisation expires after
about seven days, so a long backorder would ship with no valid authorisation. Support also reported that
"delayed" orders cause most complaints.

## Decision

A variant with no available stock cannot be bought. There are no backorders and no pre-orders.

- When `available` (decisions/inventory/domain-logic/available-is-on-hand-minus-reserved.md) is 0, the
  product page shows the variant as "Out of stock" and disables the add-to-cart button for it. A
  product whose every variant is out of stock still appears in listings, marked out of stock, sorted
  after products in stock.
- Adding to the cart is allowed up to the available quantity at the time; the cart shows a line whose
  variant later sells out as unavailable, and checkout refuses to start until it is removed or reduced.
- Reserving at checkout start and placing the order both check availability again; a shortfall is
  answered with `out_of_stock` and the lines it affects.
- The public API answers `409 out_of_stock` for the same cases.
- @actor:customer can ask to be emailed when the variant is back in stock; the email is sent once, when
  `available` goes from 0 to above 0, and reserves nothing.

## Alternatives

- **Allow backorders with an estimated date.** Rejected: no reliable supplier dates, and authorisations
  expire before long backorders ship.
- **Allow backorders and charge in full at once.** Rejected: it breaks the rule of capturing on
  shipment and turns delays into refunds.

## Consequences

- Sales are lost while a variant is out of stock; the back-in-stock list measures how many.
- Reorder points (decisions/inventory/domain-logic/reorder-points.md) matter more, since running out
  stops sales.
- Order fulfilment never waits on a supplier.
