---
title: Variants are rows of their own
description: Each variant is its own row with its own SKU, price and stock, never a JSON list on the product.
status: accepted
body-hash: e03f800bdfa59d0b8d605958f86ce679d286630920e9398427874567de24000d
---

## Context

Most products in the store come in several versions: a T-shirt in five sizes and four colours is 20
things to sell, each with its own SKU, barcode, weight, price and stock. The first prototype kept those
versions as a JSON array on the product row. It broke as soon as other components needed them: inventory
counts stock per variant and warehouse, the cart stores a variant id per line, an order line must point
at exactly what was sold, and the bulk import updates prices by SKU. Each of those had to parse the JSON,
and two merchants editing different sizes of one product overwrote each other's change.

## Decision

A variant is a row of its own in the `catalog.variant` table, with a foreign key to its product.

- Every variant has a store-wide unique `sku` (1 to 64 characters, letters, digits, `-` and `_`), an
  optional barcode, a weight in grams, a base price in minor units and up to three option values
  (for example `size=M`, `colour=navy`).
- A product has 1 to 100 variants; a product sold in one version still has exactly one variant row.
- The option axes (at most three, such as size, colour, material) are declared on the product, and no
  two variants of a product may share the same combination of option values.
- Prices, stock, cart lines, reservations and order lines all reference `variant_id`, never the product.
- A variant can be disabled on its own; a disabled variant is not offered on the storefront even when
  its product is published.

@actor:merchant edits one variant at a time; the update locks only that row, so two staff editing two
sizes never collide.

## Alternatives

- **A JSON array of variants on the product.** Rejected: every consumer parses it, uniqueness of SKUs
  cannot be enforced by the database, and concurrent edits overwrite each other.
- **Variants as separate products linked by a group id.** Rejected: the storefront, search and the
  publication state would have to reassemble the group, and publishing one product would no longer
  publish all its sizes.

## Consequences

- SKU uniqueness and foreign keys are enforced by PostgreSQL rather than by application code.
- Inventory, cart, checkout and orders can join on one stable `variant_id`.
- Reading a product page needs a join or the storefront read model
  (`decisions/catalog/contracts/storefront-read-model.md`), never a single row.
- The 100-variant limit is a hard cap; a product needing more must be split into several products.
