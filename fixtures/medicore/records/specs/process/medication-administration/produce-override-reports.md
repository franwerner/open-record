title: Produce barcode override reports
description: Weekly, each ward head nurse gets the ward's barcode override report; monthly, the pharmacy gets overrides by drug to fix bad barcodes.
components: medication-administration pharmacy
initiated-by: clock
---
## Purpose

Overrides are allowed, so they must be watched: per ward for practice, per drug for bad barcodes. Triggered by @actor:clock.

## Trigger

Every Monday at 07:00 for the weekly report; the 1st of each month at 07:00 for the monthly report.

## Main flow

1. Weekly: each ward head nurse receives the ward's overrides of the past week, by nurse, drug and reason.
2. Monthly: the pharmacy receives the network's overrides of the past month by drug and product, to fix bad barcodes.

## Scenarios

### Scenario: weekly ward report

- **GIVEN** 7 overrides on ward 3B last week
- **WHEN** Monday 07:00 comes
- **THEN** the 3B head nurse receives a report of the 7 overrides

### Scenario: monthly pharmacy report

- **GIVEN** 40 overrides on one product last month
- **WHEN** the 1st of the month 07:00 comes
- **THEN** the pharmacy report lists that product with 40 overrides
