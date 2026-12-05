---
title: Publish a product
description: A merchant makes a complete product visible on the storefront.
status: accepted
components: [catalog]
initiated-by: [merchant]
body-hash: ee7a398ec0a0f57a2be0b362ab10248886ccce2ea66333617e880f677564ce9f
---

## Purpose

@actor:merchant makes a complete product visible on the storefront, in category pages, search and the
public API, so it can be bought.

## Main flow

1. @actor:merchant opens a product in state `draft` or `unpublished` in the back office.
2. The back office shows the publishing checklist with each item met or missing.
3. @actor:merchant presses "Publish".
4. The catalog checks the product is complete: a title, a description, a primary category, at least
   one image, and at least one enabled variant with a SKU and a price greater than 0 in the base
   currency.
5. The catalog sets the state to `published`, records who published it and when, and emits
   `product.published`.
6. The storefront read model projects the product, the search index adds its document and the CDN
   purges its page.
7. The back office shows "Published" and a link to the live page.

## Branches

- **[4] The product is incomplete** → the state does not change and the back office lists every
  missing item, such as "Add at least one image".
- **[1] The product is archived** → "Publish" is not offered; an archived product cannot be published.

## Edge cases

- Variants without a price are left out of the storefront while at least one variant is complete.
- A product with no available stock can be published; it shows "Out of stock".
- Publishing twice is harmless: the second press answers "Already published" and emits nothing.

## Scenarios

### Scenario: Complete product is published

- **GIVEN** a draft with title, description, category, 3 images and 4 priced variants
- **WHEN** @actor:merchant publishes it
- **THEN** its state is `published` and it appears in its category page within 10 seconds

### Scenario: Incomplete product is refused

- **GIVEN** a draft with no image
- **WHEN** @actor:merchant publishes it
- **THEN** it stays `draft` and the back office shows "Add at least one image"

### Scenario: Unpublished product published again

- **GIVEN** a product in state `unpublished` that is complete
- **WHEN** @actor:merchant publishes it
- **THEN** it is `published` and its old URL works again
