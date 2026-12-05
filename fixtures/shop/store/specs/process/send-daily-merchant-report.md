---
title: Send the daily merchant report
description: "Every morning the merchant receives yesterday's sales, refunds and low-stock summary."
status: accepted
components: [notifications, orders, inventory]
initiated-by: [scheduler]
body-hash: 3b8aa67f2541eb8123fe8f9ab094fbef2dfdcb7ea947bb4ebdb764358c66402c
---

## Purpose

@actor:merchant starts each day knowing yesterday's sales, refunds and which variants are running out,
without opening the back office.

## Trigger

@actor:scheduler starts the report job every day at 07:00 in the store's time zone.

## Main flow

1. The job computes the reporting day: 00:00 to 24:00 of the previous day in the store's time zone.
2. It asks the orders public interface for the orders placed that day: count, gross sales,
   discounts and shipping, in minor units of the store's base currency.
3. It asks for the refunds that succeeded that day: count and total amount, and the number of
   cancelled orders.
4. It asks the inventory public interface for variants whose available stock is below their reorder
   point, with stock per warehouse, up to 50 rows.
5. It renders the `daily-sales-report` template with a comparison to the same weekday of the
   previous week.
6. It enqueues one `send-email` job per staff member subscribed to the report.

## Edge cases

- A day with no orders still sends the report, saying so.
- More than 50 low-stock variants: the report lists the 50 with the least stock and links to the
  full list in the back office.
- A day of 23 or 25 hours at a daylight-saving change is reported as it was.
- If the job fails, it is retried until 10:00; after that, the day's report is skipped and the
  failure is alerted, not sent late.

## Scenarios

### Scenario: ordinary day

- **GIVEN** 128 orders, 3 refunds and 4 low-stock variants yesterday
- **WHEN** the report job runs at 07:00
- **THEN** each subscribed staff member receives one email with those figures and the 4 variants

### Scenario: no sales

- **GIVEN** no order placed yesterday
- **WHEN** the report job runs
- **THEN** the report is sent and states that no orders were placed

### Scenario: report skipped after repeated failure

- **GIVEN** the orders interface failing from 07:00 to 10:00
- **WHEN** the last retry fails
- **THEN** no report is sent for that day and the on-call engineer is alerted
