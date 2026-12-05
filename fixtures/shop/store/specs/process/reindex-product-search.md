---
title: Reindex product search
description: When a product changes, its search document is rebuilt and sent to the search engine.
status: accepted
components: [catalog]
initiated-by: [event-bus]
body-hash: 1ca9ee5401bfb173b0bf3ede1b5afcb1ed3a96787a91adcd3ac3e9ecc9bf0418
---

## Purpose

Keep the search engine's copy of each product in step with the catalog, so search shows what is
published, at its current price, within seconds of a change.

## Trigger

@actor:event-bus delivers a product event from the outbox: `product.created`, `product.updated`,
`product.published`, `product.unpublished`, `product.archived`, `variant.price_changed` or
`category.moved` (one event per product affected).

## Main flow

1. The indexer receives the event with its product id and version.
2. The indexer reads the version of the product's current document in the engine.
3. If the event's version is not newer, the indexer acknowledges it and stops.
4. The indexer reads the product from the storefront read model.
5. If the product is published, the indexer builds the search document: titles and descriptions per
   language, option values, category paths, prices per currency, availability and the boost @actor:merchant set.
6. The indexer upserts the document, or deletes it when the product is not in the read model.
7. The indexer acknowledges the event and records the delay from commit to index.

## Edge cases

- Two events for the same product arrive out of order: the older one is skipped by the version check.
- The engine fails or times out: the event is retried 5 times, with backoff from 1 second doubling to
  16 seconds, then moved to the dead-letter queue and an alert is raised.
- A `category.moved` event for a subtree of 1,000 products is fanned out into one event per product.
- The weekly full rebuild builds a new index and switches the alias; events arriving meanwhile are
  applied to both indexes.

## Scenarios

### Scenario: Published product becomes searchable

- **GIVEN** a draft product titled "Wool scarf"
- **WHEN** it is published
- **THEN** a search for "wool scarf" returns it within 5 seconds

### Scenario: Unpublished product is removed

- **GIVEN** a published product in the index
- **WHEN** `product.unpublished` is delivered
- **THEN** its document is deleted from the index

### Scenario: Stale event is ignored

- **GIVEN** the index holds version 8 of a product
- **WHEN** an event for version 7 is delivered
- **THEN** the document stays at version 8 and the event is acknowledged
