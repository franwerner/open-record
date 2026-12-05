---
title: Products are archived, never deleted
description: A product that was ever ordered is archived instead of deleted, so past orders still resolve it.
status: accepted
serves: [specs/lifecycle/product-publication.md]
body-hash: b976f2c9640c413b31df46f78ada9def4440b04bc9e58ab0e471c4779d286f70
---

## Context

Orders keep their own copy of the price, name and SKU of what was sold, but the order history, returns,
refunds and sales reports still follow the `variant_id` back to the catalog for images, the current
category and the product's tax class. Deleting a product with past orders broke the return flow for its
@actor:customer and left sales reports with unnamed lines. Orders are kept seven years, so the products
they point to must resolve for at least that long.

## Decision

A product that was ever ordered is archived instead of deleted.

- Archiving sets the state `archived` (`specs/lifecycle/product-publication.md`): the product leaves the
  storefront at once, as any unpublished product does, and cannot be published again.
- A product that was never in any order, such as a draft or a test product, may be deleted for good by
  @actor:merchant; the back office offers "Delete" only in that case and "Archive" otherwise.
- Variants follow the same rule one by one: a variant that was ordered is archived with its SKU kept
  reserved, so the SKU can never be reused for something else.
- Archived products keep their rows, prices, images and categories; their images stay in object storage.
- An archived product is hidden from the back office lists by default and can be found with an
  "Archived" filter.
- Archived products are deleted with the last order that references them, when the seven-year order
  retention ends (`decisions/orders/data-lifecycle/orders-kept-seven-years.md`).

## Alternatives

- **Hard delete with nullable references from orders.** Rejected: returns and reports lose the product.
- **Soft delete with a `deleted_at` column on every query.** Rejected: archiving is the same idea, but as
  a state of the lifecycle that the read model already filters.
- **Copying everything needed onto the order line.** Rejected as the only measure: the order already
  copies price and name, but images and tax class would make every line heavy.

## Consequences

- Product and variant tables grow monotonically over seven years; about 1,500 products a year are
  expected to be archived, which the tables handle easily.
- A SKU is never reused, which keeps reports unambiguous but forces new SKUs for relaunches.
- A product archived by mistake cannot be republished; it has to be duplicated as a new draft.
