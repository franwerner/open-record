---
title: Cart totals are returned broken down
description: The cart API returns subtotal, each discount, shipping, tax and total as separate amounts.
status: accepted
body-hash: 595cf37b6fff0cc6f7a750e86c344ecafadb2bd68d2554f2ab996b12f63fb2b4
---

## Context

The storefront, the mobile app and integrators of the public API all display cart totals. When the cart
API returned only a `total`, each client recomputed the rest itself to show the discount and shipping
lines, and they disagreed with the server and with each other by a cent after rounding. Showing
@actor:customer why a total is what it is also needs every discount named.

## Decision

The cart API returns subtotal, each discount, shipping, tax and total as separate amounts, all computed
on the server.

- `subtotal`: the sum of the lines at their current unit price times quantity, before discounts.
- `discounts`: a list with one entry per applied coupon, each with its `code`, a `label` for display, its
  `scope` (`line` or `order`) and its `amount`.
- `shipping`: the price of the chosen shipping option, or `null` until an address and option are chosen.
- `tax`: the tax on the discounted lines and shipping, or `null` until a shipping address is known,
  since the tax depends on the destination; `tax_included` says whether prices already include it.
- `total`: subtotal minus discounts plus shipping plus tax when not included.
- Each line also carries its `unit_price`, `line_subtotal`, `line_discount` and `line_total`.
- Every amount is `{"amount": <minor units>, "currency": "<ISO 4217>"}`, all in the cart's currency.
- The identity holds exactly: `total = subtotal - sum(discounts) + shipping + tax` (tax added only when
  not included), and the sum of `line_total` equals `subtotal - sum(discounts)`.

## Alternatives

- **Return only the total.** Rejected: every client recomputes the parts and gets them wrong.
- **Return the breakdown as preformatted strings.** Rejected: clients cannot sum or compare them, and
  formatting belongs to the client's locale.

## Consequences

- Clients display totals without any arithmetic, and all of them agree.
- Adding a new kind of charge (a gift-wrap fee, for example) is a contract change of the public API and
  follows its versioning rules.
- The cart response is larger, about 1.5 KB for a 5-line cart.
