---
title: Bulk import products
description: A merchant uploads a CSV that creates or updates many products at once, reporting each failed row.
status: accepted
components: [catalog]
initiated-by: [merchant]
body-hash: 5c9166d2e113f96dce57c9b74519c7a316075899b132ca23b62c902e4873bd6b
---

## Purpose

@actor:merchant creates or updates many products at once from a CSV file, and learns exactly which rows
failed and why, so they can be fixed and uploaded again.

## Main flow

1. @actor:merchant downloads the import template from "Products > Import".
2. @actor:merchant fills it, one row per variant, keyed by `sku`, with `product_handle`, title,
   category, option values, weight and price per currency.
3. @actor:merchant uploads the file.
4. The catalog checks the file: UTF-8, at most 20 MB and 10,000 rows, and a header with known columns.
5. The catalog starts an import job and the back office shows its progress.
6. The job validates and applies each row in its own transaction: an unknown SKU creates a variant and,
   when needed, its product in state `draft`; a known SKU updates it.
7. When the job ends, the back office shows the counts of created, updated, unchanged and failed rows.
8. @actor:merchant downloads the CSV of failed rows, each with its line number and reason.

## Branches

- **[4] The file fails the check** → nothing is applied and the back office says why, such as "Unknown
  column: colour_name".
- **[7] No row failed** → no failure file is offered.

## Edge cases

- Rows of one product are applied together in file order; if its first row fails, the product's other
  rows fail with `product_not_created`.
- A row that changes nothing counts as unchanged, so uploading the same file twice is harmless.
- An import never publishes, unpublishes or archives a product.

## Scenarios

### Scenario: Partial import

- **GIVEN** a file of 500 rows where line 37 has the price "12,5O"
- **WHEN** @actor:merchant uploads it
- **THEN** 499 rows are applied and the failure file lists line 37 with `invalid_price`

### Scenario: Unknown column refuses the file

- **GIVEN** a file whose header has a column `colour_name`
- **WHEN** @actor:merchant uploads it
- **THEN** no row is applied and the back office shows "Unknown column: colour_name"

### Scenario: Re-upload of the same file

- **GIVEN** a file already imported successfully
- **WHEN** @actor:merchant uploads it again
- **THEN** every row is reported as unchanged
