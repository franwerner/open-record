---
title: Totals are never taken from the client
description: Every total is computed on the server; amounts the browser sends are ignored.
status: accepted
serves: [specs/flow/review-and-place-order.md]
body-hash: 7ea325d9eaeb1d62067389da22ed20491f16a9b92159a5ac0cdc3e9acc261371
---

## Context

The storefront and the public API both show prices and totals, and early versions of the checkout form
posted the total shown on the page back with the order. A penetration test changed that field from
189.00 to 1.89 and the order was placed and authorised at 1.89. Coupons, shipping prices and taxes are
also displayed to the shopper, and each of them could be altered the same way.

## Decision

Every total is computed on the server; amounts the browser or an API client sends are ignored.

- The cart and place-order APIs accept only identifiers and quantities: variant ids, quantities, coupon
  codes, the chosen shipping option id and the address. They accept no price, discount, tax or total.
- Unknown fields in a request body, including `price`, `total` or `discount`, are ignored without error,
  so older clients keep working; they are never read.
- At place order, checkout recomputes the totals from the catalog, the coupons, the quoted shipping
  option and the tax service, and authorises exactly that amount with @actor:payment-provider.
- The place-order request carries the total the shopper saw only as `expected_total`; if it differs from
  the recomputed total, the order is not placed and the API answers `409 totals_changed` with the new
  breakdown, so the shopper confirms the new amount.
- A shipping option id is valid only for the address and cart it was quoted for, for 15 minutes.

## Alternatives

- **Trust the client total and verify it with a signature.** Rejected: signatures expire and still need
  the server-side computation to check them.
- **Recompute but accept the lower of the two totals.** Rejected: still lets a client lower the price.
- **Recompute silently and charge whatever it gives.** Rejected: charging an amount the shopper never saw
  breaks trust; the 409 asks first.

## Consequences

- A tampered request can at worst place an order at the real price.
- Every place-order call pays for a full recomputation, including the tax service call.
- A price change between review and place order costs the shopper one more confirmation.
