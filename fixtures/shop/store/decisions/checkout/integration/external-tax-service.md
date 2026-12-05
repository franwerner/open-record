---
title: Taxes come from an external service
description: Taxes are computed by an external tax service, with a fallback rate table when it does not answer in time.
status: accepted
serves: [specs/rule/tax-calculation.md]
body-hash: 8900243787577f36470f15311ea2c9047906951402b5303e37c36fd3f15c09f5
---

## Context

Shopfront ships to customers in several countries, and in some of them (the United States, Canada) the
tax rate depends on the state, province or even postal code. Rates change several times a year, and
keeping a table of thousands of jurisdictions correct is a full-time job nobody on the team holds. Tax is
needed on every checkout step that shows totals, so the source must answer fast: the checkout latency
budget leaves 800 ms for it (`specs/quality/checkout-latency.md`).

## Decision

Taxes are computed by an external tax service, reached through a `TaxCalculator` port owned by checkout.

- Checkout sends the shipping address, each line's amount in minor units, quantity and tax class, and
  the shipping amount; the service answers the tax per line and per jurisdiction.
- Results are cached for 15 minutes per address and cart contents hash, so moving between checkout
  steps does not call again.
- The call has an 800 ms timeout (`decisions/checkout/runtime/checkout-step-timeouts.md`). On a timeout
  or an error, checkout uses a fallback rate table: one rate per country (and per state or province
  where needed) and tax class, kept in configuration and reviewed monthly against the service.
- An order placed with fallback rates carries `tax_estimated: true`. A job recomputes its tax with the
  service within one hour and records the difference for accounting; the amount charged to
  @actor:customer is never changed afterwards.
- At placement, the tax is computed once more and stored on each order line, so later changes in rates
  never touch a placed order.

## Alternatives

- **Maintain our own rate tables.** Rejected: thousands of jurisdictions change several times a year,
  and an error is a compliance problem.
- **Fail checkout when the service does not answer.** Rejected: a tax outage would stop every sale.
- **Compute tax only at placement.** Rejected: totals shown on the review step would change on placing.

## Consequences

- Tax correctness depends on a vendor and a contract with it.
- During an outage, some orders carry estimated tax, and @actor:merchant absorbs any shortfall.
- The fallback table is configuration that must be kept roughly current.
