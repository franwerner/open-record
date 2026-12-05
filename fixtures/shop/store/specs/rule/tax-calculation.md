---
title: Tax calculation
description: "Which tax applies to an order line, based on the shipping address and the product's tax class."
status: accepted
components: [checkout]
body-hash: 8aff7b1d836b6842bb47406d5298ccf107d13245749fe7c026a97b14cb3b55e8
---

## Purpose

Says which tax applies to each order line and to shipping, so totals shown during checkout match what
is charged and what the order records.

## Rule

- Tax is decided by the shipping address, never the billing address: its country, and its state or
  province in the United States and Canada.
- Each product has one tax class: `standard`, `reduced` or `zero`. The rate for a line is the rate of
  its class at the destination, as answered by the tax service.
- Prices shown in countries with VAT or GST include tax; prices shown in the United States and Canada
  exclude it, and tax is added as its own line on the review step.
- Discounts reduce the taxable amount of the lines they apply to before tax is computed.
- Shipping is taxed at the highest rate among the order's lines, where the destination taxes shipping.
- Tax is computed per line on the line's total and rounded per line to the minor unit, as set in
  `specs/rule/money-rounding.md`; the order's tax is the sum of its lines plus shipping tax.
- When the tax service does not answer within 800 ms, rates come from the fallback table and the order
  is marked `tax_estimated`; what @actor:customer is charged is never changed afterwards.
- A placed order keeps the tax of each line as computed at placement.

## Scenarios

### Scenario: Reduced rate in Germany

- **GIVEN** a book in class `reduced` priced 20.00 EUR including tax, shipped to Germany
- **WHEN** tax is computed
- **THEN** the line carries 7% tax, 1.31 EUR, and the price shown stays 20.00 EUR

### Scenario: Sales tax added in the United States

- **GIVEN** a cart of 50.00 USD shipped to an address in Texas
- **WHEN** the review step is shown
- **THEN** the state and local rate is added as a separate tax line on top of 50.00 USD

### Scenario: Billing address in another country

- **GIVEN** a shipping address in France and a billing address in Spain
- **WHEN** tax is computed
- **THEN** French rates apply

### Scenario: Tax service unavailable

- **GIVEN** the tax service does not answer within 800 ms
- **WHEN** the order is placed
- **THEN** fallback rates are used and the order is marked `tax_estimated`
