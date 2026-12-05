---
title: Every order change is audited
description: Each change to an order records who made it, when and what it was before.
status: accepted
body-hash: cee897dc3a9359ae2d38a1652660b2f530a9915f82ffa5a7686442931df98918
---

## Context

Orders are changed by many hands: @actor:customer cancels or asks for a return, @actor:support-agent
edits items and addresses, @actor:warehouse-staff start picking, events from payments and carriers move
the status. When a dispute arrives (a chargeback, a complaint that an address was changed), support
needs to know who changed what and when, and the application logs are kept only for 30 days and do not
hold the previous values.

## Decision

Every change to an order writes an audit entry in the same transaction as the change, in the
`order_audit` table.

- An entry holds: the order id, the time, who made the change (a person's account id with its role,
  or `system` with the event or job name), the action (`status_changed`,
  `line_added`, `line_removed`, `quantity_changed`, `address_changed`, `return_requested`, …), the
  fields changed with their values before and after, and a free-text reason when one was given.
- Personal values (addresses, phone numbers) are stored in the entry as they were, because the entry
  is evidence; the entry is kept and deleted with its order
  (decisions/orders/data-lifecycle/orders-kept-seven-years.md).
- Entries are append-only: the application role can insert into `order_audit` but not update or delete.
- @actor:support-agent sees the trail as a timeline on the order in the back office. @actor:customer
  sees only status changes on the order page.
- A change made by a job that touches many orders records one entry per order, not one per job.

## Alternatives

- **Rely on application logs.** Rejected: 30-day retention, no previous values, and personal data is
  redacted from them.
- **Database triggers writing a generic history table.** Rejected: they cannot know which person or
  event asked for the change, or why.
- **Event sourcing for orders.** Rejected: a full rewrite of the orders module for a need that one
  table meets.

## Consequences

- Every order write is one more insert; at about 12 changes per order the table grows twelve times
  faster than orders.
- A code path that changes an order without writing an entry is a defect; a test covers each action.
- Disputes and chargebacks can be answered from the back office without engineering help.
