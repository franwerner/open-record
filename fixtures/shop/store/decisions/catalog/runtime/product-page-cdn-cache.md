---
title: Product pages cached at the CDN
description: Product pages are cached at the CDN for 60 seconds and purged when the product is published or its price changes.
status: accepted
serves: [specs/flow/view-a-product.md, specs/quality/product-page-load.md]
body-hash: 6b4d9e7d8009de15b261490de670e75e18c6980ac833cfad59753a053183aa47
---

## Context

Product pages are the most requested pages of the storefront: about 70% of page views, rising to 400
requests per second during a sale. Rendering one at the origin costs 60 to 120 ms and three read-model
queries. Most of a product page changes rarely; what changes and matters is the price, whether the
product is published, and stock availability. `specs/quality/product-page-load.md` asks for a largest
contentful paint under 2.5 s at the 75th percentile on mobile.

## Decision

The HTML of a product page is cached at the CDN for 60 seconds and purged on the changes that must show
at once.

- The page is served with `Cache-Control: public, s-maxage=60, stale-while-revalidate=30` and a
  surrogate key `product-<product_id>`.
- The cached page is the same for every visitor: it holds no cart, no name of @actor:customer and no
  personalised content; those load afterwards from the cart and account APIs, which are never cached.
- Prices are cached per currency: the currency is part of the cache key, taken from the `sf_currency`
  cookie, so a page in GBP is never served to a visitor seeing EUR.
- A purge by surrogate key is sent when the product is published, unpublished or archived, and when a
  variant's price changes, including a scheduled price switching on.
- Stock availability on the page is the stock state at render time; the exact count shown at checkout
  comes from inventory, uncached.
- A purge is sent from the handler of the product event, after the read model is updated, never from
  the request that changed the product.

## Alternatives

- **No CDN cache for HTML.** Rejected: every view hits the origin, and a sale needs four times the
  servers.
- **A long TTL (one hour) with purges only.** Rejected: a missed purge would show a stale price for an
  hour; 60 seconds bounds the damage.
- **Caching only at the origin.** Rejected: saves rendering but not the round trip for visitors in other
  countries.

## Consequences

- At normal load about 95% of product page requests are answered by the CDN.
- Availability shown on the page can be up to 60 seconds old; a product may show "in stock" and then be
  refused when added to the cart.
- A failed purge leaves a stale page for at most 90 seconds (60 plus the stale window).
- Personalised fragments need their own requests, which the page makes after it loads.
