---
title: CSV import is applied row by row
description: A bulk import applies each valid row and reports each invalid one, instead of all or nothing.
status: accepted
serves: [specs/flow/bulk-import-products.md]
body-hash: f156cb49a7e5f9977842bbbfbe53cb0ed1b57e4a5ba7deaac3e49de5ae348c62
---

## Context

@actor:merchant updates the catalog in bulk from a spreadsheet: seasonal launches of 300 products,
price updates of 2,000 variants, supplier feeds. The first import was all or nothing: a file of 5,000
rows with one malformed price was refused entirely, and @actor:merchant had to find the error, fix it and
upload again, often several times. Partial success is what merchants asked for, as long as they can see
exactly which rows did not apply.

## Decision

A bulk import applies each valid row and reports each invalid one, instead of all or nothing.

- A file is a UTF-8 CSV of at most 10,000 rows and 20 MB, with a header row naming the columns of the
  published import template; unknown columns refuse the whole file before any row is applied.
- Each row is identified by its `sku`: an unknown SKU creates a variant (and its product when the
  `product_handle` is new), a known SKU updates it.
- The file is processed by a background job; each row is validated and applied in its own transaction,
  so a failing row leaves no partial change and does not stop the others.
- Rows are applied in file order; rows of one product are grouped so the product is created once.
- Imported products are created unpublished; an import never publishes or archives.
- When the job ends, the result lists applied, unchanged and failed rows, and offers a CSV of the failed
  rows with their line number and a reason (`invalid_price`, `unknown_category`, `duplicate_sku`,
  `missing_required_column`), ready to fix and upload again.
- Uploading the same file twice is harmless: rows that change nothing are reported as unchanged.

## Alternatives

- **All or nothing in one transaction.** Rejected: one bad row blocks thousands of good ones, and a
  transaction over 10,000 rows holds locks for minutes.
- **Validate everything first, then apply only if all pass.** Rejected: still all or nothing, just
  faster to fail.
- **Apply valid rows silently and drop invalid ones.** Rejected: @actor:merchant must know what did not apply.

## Consequences

- A file can leave the catalog partly updated; the report is the only record of which part.
- A row that depends on a failed earlier row (a variant of a product whose first row failed) fails too,
  with the reason `product_not_created`.
- Imports emit one event per changed product, so a large import causes a burst of reindexing.
