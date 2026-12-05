---
title: A read model for the storefront
description: "The storefront reads a denormalised product read model, never the catalog's write tables."
status: accepted
serves: [specs/flow/browse-a-category.md, specs/flow/view-a-product.md]
body-hash: 684a3232e1803fe3a138d8ba0fe6d17d232851564f6d530de2dd7caa466890e2
---

## Context

The catalog's write model is normalised for editing: products, variants, option values, prices per
currency, images, categories and their paths are separate tables. A product page built from them needed
nine queries and joins, and a category listing of 48 products needed more. The storefront also needs
data the catalog does not own, such as whether a variant has available stock, which comes from
inventory. Every change to the write tables risked breaking the storefront, and every slow storefront
query competed with @actor:merchant editing the catalog.

## Decision

The storefront and the public product API read a denormalised read model, never the catalog's write
tables.

- The read model lives in its own schema, `storefront`, with one row per published product
  (`storefront.product`) and one per variant (`storefront.variant`).
- A product row holds what a page or listing shows: title, slug, description, primary and secondary
  category paths, image keys in order, the lowest and highest variant price per currency, and an
  `in_stock` flag.
- A variant row holds the SKU, option values, current price per currency and an availability state:
  `in_stock`, `low_stock` (5 units or fewer) or `out_of_stock`.
- It is written only by projectors that consume catalog events and inventory's `stock.availability_changed`
  events; nothing else writes it.
- Only published products are projected; an unpublished or archived product's rows are deleted.
- Every row carries the source `version`; a projector ignores an event older than the stored version.
- The read model can be dropped and rebuilt from the catalog and inventory in about 4 minutes.

## Alternatives

- **Read the write tables with views.** Rejected: views hide the joins but not their cost, and tie the
  storefront to the write schema.
- **Cache rendered pages only.** Rejected: the CDN cache (`decisions/catalog/runtime/product-page-cdn-cache.md`)
  helps pages but not listings, filters and the API.
- **Let the storefront call inventory per product.** Rejected: one call per product on every listing.

## Consequences

- A product page is one primary-key read, a listing one indexed query.
- The read model trails the catalog by the event relay delay, typically under a second.
- Changes to the write model need only the projector updated, not the storefront.
- Two copies of the product data exist; the rebuild is the repair for any drift.
