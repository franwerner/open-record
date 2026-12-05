---
title: Customers are charged in the currency shown
description: The customer is charged in the currency the prices were shown in, and conversion is left to the provider.
status: accepted
serves: [specs/rule/supported-currencies.md]
body-hash: 5cc86f1d71ea4e05d9268bfa086e466893c8342d7e00e21b46f7267508756d22
---

## Context

Shopfront shows prices in several currencies (`specs/rule/supported-currencies.md`). If the store
charged in its base currency while showing another, the card statement would show a different amount
from the one on the order, converted by the issuer at its own rate and often with a foreign transaction
fee. Before this decision, 1 in 40 support contacts from customers outside the eurozone was about that
difference.

## Decision

@actor:customer is charged in the currency the prices were shown in, and conversion is left to
@actor:payment-provider.

- The cart's currency is fixed when checkout starts and copied onto the order. Every amount on the
  order, the authorisation, each capture and each refund is in that currency.
- Prices in each currency come from the catalog; checkout never converts an amount itself.
- The provider settles to the store's bank account in the base currency, converting at its rate. The
  settled amount and the rate are recorded from the provider's settlement reports, for accounting only.
- A refund is made in the order's currency, for the amount originally paid, so the person gets back what
  they saw, whatever the rate has done since.
- Store credit is held per currency and spent only on orders in the same currency
  (`decisions/payments/domain-logic/store-credit-ledger.md`).
- Changing currency during checkout starts checkout again.

## Alternatives

- **Charge in the base currency, show converted prices.** Rejected: the charged amount would differ
  from the order, plus issuer fees.
- **Convert ourselves and charge in the display currency.** Rejected: we would carry the exchange risk
  and need our own rate source.
- **Show only the base currency.** Rejected: conversion would fall on the person shopping.

## Consequences

- The amount on the order, the email and the card statement match.
- The store carries the provider's conversion fee and the exchange movement between charge and
  settlement.
- Reports in the base currency rely on the provider's settlement data, which arrives a day later.
