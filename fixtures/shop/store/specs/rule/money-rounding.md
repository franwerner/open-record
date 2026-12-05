---
title: Money rounding
description: How amounts are rounded when discounts, taxes and currency conversions produce fractions.
status: accepted
components: [catalog, cart, checkout, payments]
body-hash: 4c0886afedca389417ef4e01a0c932a88235a55d45ca4092852e02b15c4026ea
---

## Purpose

Fix where and how a fraction of a minor unit is rounded, so the catalog, the cart, checkout and payments
produce the same amounts and every total equals the sum of its parts.

## Rule

- Amounts are integer minor units (`decisions/catalog/data/money-as-minor-units.md`); a fraction can
  only come from a percentage discount, a tax rate or a currency conversion.
- A fraction is rounded to the nearest minor unit, with an exact half rounded away from zero
  (2.5 cents becomes 3 cents, -2.5 becomes -3).
- Each amount is rounded once, where it is produced, and never re-rounded from a rounded sum.
- A percentage line discount is computed and rounded per line, on the line's subtotal, not per unit.
- A fixed or percentage order discount is computed on the subtotal after line discounts, rounded, then
  spread over the lines in proportion to their amounts by the largest-remainder method, so the shares
  add up exactly to the discount.
- Tax is computed and rounded per line on the line's discounted amount, and per shipping charge; the
  order's tax is the sum of the rounded line taxes.
- A converted price is the base price times the day's rate, rounded once to the target currency's minor
  unit (`specs/rule/supported-currencies.md`).
- A partial refund of a line returns that line's rounded amounts, never a recomputation.

## Scenarios

### Scenario: Half rounds away from zero

- **GIVEN** a line of 19.99 EUR and a 15% line discount
- **WHEN** the discount is computed (2.9985 EUR)
- **THEN** the discount is 3.00 EUR and the line total is 16.99 EUR

### Scenario: Order discount spread without a lost cent

- **GIVEN** three lines of 10.00 EUR and a fixed order discount of 10.00 EUR
- **WHEN** the discount is spread over the lines
- **THEN** the shares are 3.34, 3.33 and 3.33 EUR and they sum to 10.00 EUR

### Scenario: Tax per line

- **GIVEN** two lines of 0.05 EUR each at a 20% tax rate
- **WHEN** tax is computed
- **THEN** each line's tax is 0.01 EUR and the order's tax is 0.02 EUR

### Scenario: Converted price

- **GIVEN** a base price of 19.99 EUR and a EUR to USD rate of 1.0835
- **WHEN** the USD price is derived (21.659165)
- **THEN** the USD price is 21.66 USD
