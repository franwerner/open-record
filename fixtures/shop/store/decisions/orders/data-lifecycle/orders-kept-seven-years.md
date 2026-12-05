---
title: Orders are kept seven years
description: Orders and their lines are kept for seven years for accounting, then deleted.
status: accepted
serves: [specs/rule/personal-data-retention.md]
body-hash: 4e666db582d2315df6103a967fc283dc43f85fa2eb88b0b77c2dbf3d9421c681
---

## Context

Orders are accounting records: tax authorities in the store's markets require sales records, invoices
and refunds to be kept between six and ten years, seven in the strictest market that applies to most
sales. Orders also hold personal data (names, addresses, email), which data-protection law says must
not be kept longer than needed (specs/rule/personal-data-retention.md). A store that never deletes orders
keeps personal data without a reason; one that deletes them early fails an audit.

## Decision

Orders and everything attached to them are kept for seven years after the end of the financial year in
which the order was closed, cancelled or returned, then deleted.

- What is kept: the order, its lines with their snapshot prices, shipments and tracking events,
  returns, the order's audit trail and the invoice and credit note PDFs.
- Deletion runs as a monthly job started by @actor:scheduler on the 1st at 03:00. It hard-deletes the
  rows in batches of 1,000 and removes the PDFs from object storage. Payment records follow payments'
  own retention.
- When @actor:customer deletes their account, the account is anonymised after 30 days
  (decisions/accounts/data-lifecycle/deletion-grace-period.md). Their orders stay, linked to the
  anonymised account id, with the order's own copy of the shipping and billing addresses, until the
  seven years end, because the invoice requires them.
- Before deletion an order may be exported to the accounting archive, which keeps only totals per day,
  country and tax rate, with no personal data.
- A legal hold flag set by @actor:merchant stops deletion of an order until it is cleared.

## Alternatives

- **Keep orders forever.** Rejected: keeps personal data with no legal basis.
- **Anonymise orders after seven years instead of deleting.** Rejected: the daily aggregates already
  keep the statistics, and an anonymised order still has to be stored and migrated.
- **Ten years everywhere.** Rejected: longer than any market requires for most sales.

## Consequences

- The orders tables grow for seven years before they reach a steady size.
- Every change to the order schema must keep seven-year-old rows readable.
- Order history shown to @actor:customer stops at seven years.
