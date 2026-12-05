---
title: Money as integer minor units
description: Every amount is stored as an integer number of minor units with an ISO 4217 currency code, never as a float.
status: accepted
serves: [specs/rule/money-rounding.md]
body-hash: cce10bb3f20de80a7f8fbeda351f883f8d5293f31889c327a6ededb829006470
---

## Context

Prices, discounts, taxes, shipping fees and refunds move through every component, from the catalog to
@actor:payment-provider. Binary floating point cannot represent 0.10 exactly: a test cart of three items at
19.99 produced 59.969999999999 and a one-cent difference between the cart total and the captured amount.
The store sells in EUR, GBP and USD (`specs/rule/supported-currencies.md`), all with two decimals, and
@actor:payment-provider's API takes integer amounts in minor units.

## Decision

Every amount, in every component, is an integer number of minor units paired with an ISO 4217 currency
code: 1999 with `EUR` is 19.99 euros.

- In PostgreSQL an amount is a `bigint` column plus a `char(3)` currency column; `numeric`, `real` and
  `double precision` are not used for money.
- In code an amount is a `Money` value of `(minor_units int64, currency string)`; adding or comparing
  two amounts of different currencies is an error, never an implicit conversion.
- In the public API and in events an amount is `{"amount": 1999, "currency": "EUR"}`; the API never
  sends or accepts a decimal string or a float.
- Only the display layer turns minor units into a formatted string, using the shopper's locale.
- Where an operation yields a fraction of a minor unit (a percentage discount, a tax rate, a currency
  conversion), it is rounded once, at the point described in `specs/rule/money-rounding.md`.
- Currencies whose minor unit is not 1/100 are not supported; adding one needs this decision revisited.

## Alternatives

- **Floating point amounts.** Rejected: representation errors accumulate and totals drift by a cent.
- **`numeric(12,2)` decimals.** Rejected: exact in the database but not in the languages and JSON on the
  way, where they become floats again, and the precision is tied to two decimals.
- **Decimal strings in the API.** Rejected: every client must parse them, and the provider wants
  integers anyway.

## Consequences

- Sums and comparisons are exact; the cart total, the order total and the captured amount agree to the
  minor unit.
- Every amount must carry its currency; a bare integer is a defect a review should catch.
- Formatting for display is a separate step every client has to do.
