---
title: Addresses are copied onto the order
description: The order keeps a copy of the shipping and billing addresses, so editing an address book never changes a past order.
status: accepted
body-hash: 0ed389619018f741b12da08777b74517d2ecf1ff58476d127dc1e6d9dc6d0e99
---

## Context

A logged-in shopper keeps addresses in an address book and edits them over time: a move, a typo fix, a
new company name. Orders, invoices and shipping labels must keep showing where an order was actually
sent. When the first version referenced address book rows, a person who moved changed the delivery
address shown on invoices from two years earlier.

## Decision

The order keeps its own copy of the shipping address and the billing address, taken when the order is
placed.

- The copy holds every field as normalised by address validation, plus its validation outcome
  (`valid`, `corrected` or `unverified`) and, when it came from the address book, the id of the entry it
  was copied from, for display only.
- Nothing ever writes from the order back to the address book, or from the address book to the order.
- Changing a placed order's address is done on the order's copy, by @actor:support-agent, while the
  order has not shipped (`specs/flow/edit-an-order-before-shipping.md`); it recalculates taxes and
  shipping, and the change is recorded in the order's audit trail.
- When @actor:customer types a new address at checkout, it is saved to the address book only if they
  tick "save this address"; the order's copy is written either way.
- The copied addresses are personal data and follow the order's retention: seven years, then deleted
  with the order (`decisions/orders/data-lifecycle/orders-kept-seven-years.md`).

## Alternatives

- **Reference the address book entry.** Rejected: editing or deleting an entry rewrites history.
- **Version the address book and reference a version.** Rejected: more machinery than a copy, and
  addresses typed at checkout without an account have no book to version.

## Consequences

- An invoice, a label or a past order always shows the address it was sent to.
- An address correction after placement must be made on the order, not in the address book.
- Address data is duplicated per order, and deleting an account must also anonymise the copies it no
  longer needs, under `specs/rule/personal-data-retention.md`.
