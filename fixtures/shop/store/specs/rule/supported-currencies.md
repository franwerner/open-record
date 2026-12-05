---
title: Supported currencies
description: "Which currencies prices are shown and charged in, and how they relate to the store's base currency."
status: accepted
components: [catalog, payments]
body-hash: 770f65e1a67a20f3205fe4c4941d3bebc87e3caf89efde1f4672ae3bbf16e3a2
---

## Purpose

Fix which currencies prices are shown and charged in, and how prices in each relate to the store's base
currency, EUR.

## Rule

- The store's base currency is EUR. Prices are shown and charged in EUR, GBP and USD, all with a minor
  unit of 1/100.
- Every variant has a base price in EUR. @actor:merchant may set an explicit price in GBP or USD; where
  none is set, that price is derived from the EUR price.
- A derived price is the EUR price times the reference rate of the day, rounded as
  `specs/rule/money-rounding.md` says. Rates are fetched once a day at 06:00 UTC from the European
  Central Bank reference rates and take effect at once; if the fetch fails, the previous day's rates
  stay for up to 3 days, after which GBP and USD are hidden and only EUR is offered.
- The currency of a visit is chosen from the `sf_currency` cookie, else from the shipping country of
  @actor:customer, else from the visitor's country: GBP for the United Kingdom, USD for the United
  States, EUR otherwise. A selector in the storefront header changes it.
- A cart has one currency; changing currency reprices every line on the next read.
- The order is placed and charged in the cart's currency, and records the rate used for each derived
  price (`decisions/payments/domain-logic/charge-in-display-currency.md`).
- Reports to @actor:merchant are in EUR, converted at the rate recorded on each order.

## Scenarios

### Scenario: Derived price

- **GIVEN** a variant priced 40.00 EUR with no explicit GBP price and a rate of 0.8521
- **WHEN** a visitor browsing in GBP views it
- **THEN** the price shown is 34.08 GBP

### Scenario: Explicit price wins

- **GIVEN** a variant priced 40.00 EUR with an explicit price of 35.00 GBP
- **WHEN** a visitor browsing in GBP views it
- **THEN** the price shown is 35.00 GBP

### Scenario: Unsupported currency refused

- **GIVEN** an API request for prices in `CHF`
- **WHEN** the catalog answers it
- **THEN** it answers `400 unsupported_currency` listing EUR, GBP and USD
