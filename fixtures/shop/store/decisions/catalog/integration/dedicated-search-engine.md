---
title: A dedicated search engine for products
description: Product search runs on a dedicated full-text engine, not on database queries.
status: accepted
serves: [specs/flow/search-products.md, specs/quality/product-search-latency.md]
body-hash: 652eab1356d991be85410b250602c9d7a158ed124485bb0d6c0b3151aaa6a9eb
---

## Context

Customers search by free text: "linen shirt navy", "running shoes 43", misspelt "jeens". Search must
rank by relevance, tolerate typos, stem words in English, German and French, and return counts per
filter (category, size, colour, price range, availability) next to the results. On PostgreSQL full-text
search, a query with four facet counts over 6,000 products and 40,000 variants took 300 to 900 ms, had no
typo tolerance and loaded the same database checkout depends on. `specs/quality/product-search-latency.md`
asks for 200 ms at the 95th percentile.

## Decision

Product search runs on a dedicated OpenSearch cluster, reached only through the catalog's search port.

- The cluster has three nodes in two availability zones; one index holds one document per published
  product with its variants' options, prices per currency, category paths and availability.
- Each language has its own analysed text fields, with stemming and a fuzziness of one edit for terms
  of five letters or more.
- Facet counts are computed by the engine in the same query as the results.
- Ranking combines text relevance with a boost for products in stock and a boost of 0 to 3
  that @actor:merchant sets per product; results never include an unpublished product.
- The storefront calls the catalog's search API, never the engine directly; the API applies a 300 ms
  timeout to the engine.
- If the engine does not answer in time, the API answers `503 search_unavailable` and the storefront
  shows category navigation instead; it does not fall back to database search.

## Alternatives

- **PostgreSQL full-text search.** Rejected: too slow with facets, no typo tolerance, and it loads the
  transactional database.
- **A hosted search-as-a-service product.** Rejected for now: per-query pricing at our traffic was
  three times the cost of running the cluster, and data would leave our hosting region.
- **Search inside the read model with trigram indexes.** Rejected: helps typos but not ranking or
  facets.

## Consequences

- Search latency and load are isolated from checkout.
- The team runs and upgrades a three-node cluster, with its own monitoring and backups of the index
  definition (the data itself is rebuilt from the catalog).
- The index is eventually consistent with the catalog
  (`decisions/catalog/runtime/search-index-updated-from-events.md`).
