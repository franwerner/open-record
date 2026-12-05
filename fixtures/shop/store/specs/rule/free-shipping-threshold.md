---
title: Free shipping threshold
description: When an order qualifies for free shipping.
status: accepted
components: [checkout, cart]
body-hash: 4430e1fddb07dd532f06da9368d10c0d859b2b225393d19e65fc74e4a4beaa58
---

## Purpose

Says when an order ships for free, so the cart and checkout show the same answer and @actor:customer can
see how far they are from it.

## Rule

- An order qualifies when its subtotal after discounts reaches the threshold for its currency:
  50.00 EUR, 50.00 USD or 45.00 GBP. Thresholds are settings, one per supported currency.
- The subtotal is the sum of the lines after line and order discounts, before tax and shipping. Store
  credit is a way to pay, not a discount, and does not lower it.
- A qualifying order gets the cheapest standard option for 0.00. Express and next-day options keep their
  quoted price.
- The threshold applies to every shipping country.
- The cart shows the amount left to the threshold while the subtotal is below it.
- The rule is checked again at placement; if a change brought the subtotal under the threshold, the
  order is refused with `cart_changed` and the shipping price is shown.

## Scenarios

### Scenario: Subtotal reaches the threshold

- **GIVEN** a cart in EUR with a subtotal of 52.00 EUR after a coupon
- **WHEN** the shipping options are shown
- **THEN** the cheapest standard option costs 0.00 EUR and express keeps its price

### Scenario: Coupon brings the subtotal under

- **GIVEN** a cart of 55.00 EUR and a coupon of 10%
- **WHEN** the coupon is applied
- **THEN** the subtotal is 49.50 EUR, standard shipping is charged, and the cart shows 0.50 EUR left to free shipping

### Scenario: Store credit does not count

- **GIVEN** a cart with a subtotal of 48.00 EUR and 20.00 EUR of store credit applied
- **WHEN** the shipping options are shown
- **THEN** standard shipping is charged
