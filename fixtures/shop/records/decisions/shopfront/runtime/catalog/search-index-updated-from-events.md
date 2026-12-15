title: The search index is updated from events
description: The product search index is updated asynchronously from product events, so search may lag a few seconds behind the catalog.
serves: specs/process/reindex-product-search.md
depends-on: decisions/shopfront/runtime/transactional-outbox.md
---
## Context

Product search runs on a dedicated engine (`decisions/shopfront/integration/catalog/dedicated-search-engine.md`)
that keeps its own copy of every published product. The copy must follow the catalog: a new product,
a new price, an unpublished product. Writing to the engine inside the request that changes the product
made a slow or unavailable engine fail the save of @actor:merchant, and a crash between the database commit and
the engine call left the two disagreeing with nothing to repair it.

## Decision

The search index is updated asynchronously from product events relayed by the transactional outbox
(`decisions/shopfront/runtime/transactional-outbox.md`).

- Every catalog change writes its event to the outbox in the same transaction: `product.created`,
  `product.updated`, `product.published`, `product.unpublished`, `product.archived`,
  `variant.price_changed` and `category.moved`.
- @actor:event-bus delivers each event to the search indexer, which rebuilds the whole search document
  of the product from the storefront read model and upserts it, or deletes it when the product is no
  longer published (`specs/process/reindex-product-search.md`).
- Documents carry the product's `version`; the indexer ignores an event older than the version already
  indexed, so delivery out of order is harmless.
- A failed update is retried 5 times with exponential backoff from 1 second; after that the event goes
  to a dead-letter queue and an alert is raised.
- A full rebuild into a fresh index, followed by an alias switch, runs every Sunday at 04:00 UTC and on
  demand, to repair any drift.

## Alternatives

- **Synchronous writes to the engine in the request.** Rejected: couples the save of @actor:merchant to the
  engine's availability, and a crash leaves the two inconsistent.
- **Periodic batch reindex every few minutes.** Rejected: up to minutes of lag for an unpublished
  product, and wasted work on the 99% that did not change.
- **Change data capture from the database log.** Rejected: works, but adds infrastructure and reads the
  catalog's tables from outside the component.

## Consequences

- Search lags the catalog by a few seconds: the target is 5 seconds at the 95th percentile from commit
  to searchable.
- After unpublishing a product, @actor:merchant may still see it in search results for a few
  seconds; the product page itself is already gone (`decisions/shopfront/domain-logic/catalog/unpublished-is-invisible.md`).
- The engine can be down without blocking catalog edits; the backlog drains when it returns.
