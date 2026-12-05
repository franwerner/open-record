---
title: Unpublished products are invisible
description: A product that is not published is absent from every storefront page, search result and API listing.
status: accepted
serves: [specs/lifecycle/product-publication.md]
body-hash: 707ed0decd21cba99eb5d95abc5657406b96a04a67d0202c95ed4ec5c3e0c1df
---

## Context

A product is prepared in draft before it is sold, and is later unpublished when it is out of season or
withdrawn. Early versions hid unpublished products from category pages but forgot the search index, the
sitemap and the public API; a product announced for the following week was found through search and
ordered before its launch. Visibility has to be one rule applied in every place that lists or shows a
product.

## Decision

A product that is not in the `published` state of `specs/lifecycle/product-publication.md` is absent from
every storefront page, search result and API listing.

- The storefront read model contains only published products
  (`decisions/catalog/contracts/storefront-read-model.md`), and every storefront and public API read
  goes through it; this single filter is what makes the rule hold everywhere.
- Its product page answers `404 Not Found`, the same as a product that never existed, so its existence
  is not revealed.
- It is removed from the search index, the sitemap and the product feeds within the event relay delay.
- An existing cart line for it is shown as "no longer available" and cannot go through checkout
  (`decisions/cart/domain-logic/prices-recomputed-on-read.md`).
- A disabled variant of a published product is invisible in the same way, while its siblings stay.
- @actor:merchant sees unpublished products in the back office and can preview one through a signed
  preview link valid for 24 hours; the preview is never cached by the CDN.
- Past orders still show an unpublished or archived product's name, image and price, from the order's
  own copy.

## Alternatives

- **A `visible` filter in each query.** Rejected: one forgotten query is a leak, as happened with search.
- **Answering `410 Gone` for withdrawn products.** Rejected: reveals that the product existed, and the
  distinction gives nothing to @actor:customer.
- **Redirecting to the category.** Rejected for unpublished drafts, which must not hint at their
  category; kept as an option for archived products only through a redirect @actor:merchant sets.

## Consequences

- There is one place to get visibility right: the projector of the read model.
- Unpublishing takes effect within seconds, not within a request; a CDN-cached page is purged on
  unpublish.
- Links shared before unpublishing land on a 404 page.
