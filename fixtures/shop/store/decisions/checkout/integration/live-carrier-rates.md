---
title: Shipping rates are quoted live
description: "Shipping options and prices are quoted live from the carriers for the parcel's weight and destination."
status: accepted
serves: [specs/flow/choose-shipping-option.md]
body-hash: 91a75770878205d7a5778b739ef86c84c79a6c202dbe5c50fe8305a212e16975
---

## Context

Shipping prices depend on the parcel's weight, its destination and the service level, and each
@actor:carrier changes its prices several times a year and adds fuel surcharges monthly. A fixed price
table drifted by up to 18% from what the store actually paid within one quarter. The store works with
three carriers today, and each exposes a rating API.

## Decision

Shipping options and prices are quoted live from each @actor:carrier for every cart and address.

- The parcel weight is the sum of the variants' weights times their quantities, plus 200 g of packaging;
  dimensions come from the largest variant's box size.
- Checkout asks every @actor:carrier that serves the destination country in parallel, through one
  `CarrierRates` port with one adapter each, waiting at most 2 seconds for each answer
  (`decisions/checkout/runtime/checkout-step-timeouts.md`).
- Each quote becomes one option with a service level (standard, express, next-day), a price in the
  cart's currency, an estimated delivery window and a quote id. The quote is valid for 15 minutes, the
  same as the stock reservation.
- When no @actor:carrier answers in time, checkout offers the options of a flat-rate table per zone,
  kept in settings, so an order is never left without a way to ship.
- The free shipping threshold is applied on top of the quotes (`specs/rule/free-shipping-threshold.md`).
- The price shown is the price charged: placing the order with an expired quote requotes, and if the
  price changed the order is refused with `shipping_option_expired` so the new price is seen first.

## Alternatives

- **A fixed price table per zone.** Rejected: drifted by 18% in a quarter; kept only as the fallback.
- **A shipping aggregator in front of the carriers.** Rejected for now: a fee per label and one more
  vendor, for three carriers we already integrate.
- **Quote once at placement.** Rejected: the option list needs prices before the choice is made.

## Consequences

- Shipping prices follow what the store pays, surcharges included.
- Each address change costs up to three outbound calls; the 15-minute cache per address and weight
  limits repeats.
- An outage at @actor:carrier shows flat-rate prices that can be above or below the real cost.
