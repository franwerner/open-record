---
title: Edit a product price
description: "A merchant changes a variant's price now or from a future date."
status: accepted
components: [catalog]
initiated-by: [merchant]
body-hash: 016f2dabc7dbbe403f6f674f476597885f8f852c14a1550b072edc32780b36ca
---

## Purpose

@actor:merchant changes the price of a variant in one currency, either at once or from a chosen future
time, so sales and price rises happen on time without anyone online.

## Main flow

1. @actor:merchant opens a product in the back office and the price panel of one variant.
2. The back office shows the current price per currency and any scheduled changes, with their times.
3. @actor:merchant enters the new price in a currency.
4. @actor:merchant chooses "Now" or a date and time in the store's time zone.
5. @actor:merchant saves.
6. The catalog stores a new price row with its `effective_from` in UTC.
7. For "Now", the catalog emits `variant.price_changed` at once; the storefront, the search index and
   the CDN cache follow within seconds.
8. For a future time, the back office lists the change as scheduled; the job in
   `specs/process/apply-scheduled-price-changes.md` switches it on.

## Branches

- **[4] The change is a sale with an end** → @actor:merchant also gives an end time, and the back office
  schedules a second change back to the current price at that time.

## Errors facing the actor

- A price of zero or less: "Price must be greater than 0".
- A future time less than 5 minutes or more than 365 days away: "Schedule between 5 minutes and 365
  days from now".

## Scenarios

### Scenario: Immediate price change

- **GIVEN** a published variant priced 49.00 EUR
- **WHEN** @actor:merchant sets 39.00 EUR "Now"
- **THEN** the product page shows 39.00 EUR within 60 seconds and existing carts show the new price on
  their next read

### Scenario: Scheduled sale with an end

- **GIVEN** a variant priced 49.00 EUR
- **WHEN** @actor:merchant schedules 39.00 EUR from Friday 00:00 to Monday 00:00
- **THEN** two scheduled changes are listed, to 39.00 on Friday and back to 49.00 on Monday

### Scenario: Orders keep their price

- **GIVEN** an order placed at 49.00 EUR for a variant
- **WHEN** @actor:merchant changes its price to 39.00 EUR
- **THEN** the order still shows 49.00 EUR
